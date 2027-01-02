<script lang="ts">
  import {
    listTasks,
    type TaskFilters as TaskFilterParams,
  } from "$lib/api/tasks";
  import { listProjects } from "$lib/api/projects";
  import { navigate } from "$lib/router/routes";
  import { getUser } from "$lib/stores/auth.svelte";
  import TaskTable from "$lib/components/TaskTable.svelte";
  import TaskFilters from "$lib/components/TaskFilters.svelte";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import type { Task, Project } from "$lib/types/api";
  import { ACTIVE_STATUSES } from "$lib/types/api";
  import {
    parseFilters,
    replaceFilters,
    type FilterState,
  } from "$lib/router/filter-url";
  import { createLatestRequestGuard, runLatest } from "$lib/latest-request";

  let { params = {} }: { params?: Record<string, string> } = $props();

  const FILTER_DEFAULTS: FilterState = {
    project: "",
    statuses: [...ACTIVE_STATUSES],
    priorities: [],
    search: "",
    sort: "-created_at",
    offset: 0,
    tab: "assigned",
  };

  let assignedTasks = $state<Task[]>([]);
  let assignedTotal = $state(0);
  let createdTasks = $state<Task[]>([]);
  let createdTotal = $state(0);
  // True once a fetch succeeded under the current filters, so the totals
  // those filters produced are known. A hashchange that also changes
  // filters (or lands before the first load) must not clamp against totals
  // from other filters; the fetch success handler clamps instead.
  let totalsLoaded = $state(false);
  let projects = $state<Project[]>([]);
  let loading = $state(true);
  let error = $state("");

  const initial = parseFilters(window.location.hash, FILTER_DEFAULTS);
  let activeTab = $state<"created" | "assigned">(initial.tab ?? "assigned");
  let filterProject = $state(initial.project);
  let filterStatuses = $state(initial.statuses);
  let filterPriorities = $state(initial.priorities);
  let searchQuery = $state(initial.search);
  let sort = $state(initial.sort);
  let offset = $state(initial.offset);
  const limit = 50;

  const requestGuard = createLatestRequestGuard();

  function toggleStatus(s: string) {
    if (filterStatuses.includes(s)) {
      filterStatuses = filterStatuses.filter((x) => x !== s);
    } else {
      filterStatuses = [...filterStatuses, s];
    }
    offset = 0;
    totalsLoaded = false;
  }

  function togglePriority(p: string) {
    if (filterPriorities.includes(p)) {
      filterPriorities = filterPriorities.filter((x) => x !== p);
    } else {
      filterPriorities = [...filterPriorities, p];
    }
    offset = 0;
    totalsLoaded = false;
  }

  function handleProjectChange(v: string) {
    filterProject = v;
    offset = 0;
    totalsLoaded = false;
  }

  function resetFilters() {
    filterProject = "";
    filterStatuses = [...ACTIVE_STATUSES];
    filterPriorities = [];
    searchQuery = "";
    offset = 0;
    totalsLoaded = false;
  }

  function handleSort(field: string) {
    sort = sort === field ? `-${field}` : field;
    offset = 0;
    totalsLoaded = false;
  }

  function handleTabChange(tab: "created" | "assigned") {
    activeTab = tab;
    offset = 0;
  }

  function handleTaskClick(task: Task) {
    navigate(`/tasks/${task.project_slug}/${task.number}`);
  }

  function clampOffset(current: number, showTotal: number) {
    const pageOffset = Math.floor(current / limit) * limit;
    const lastOffset = showTotal > 0 ? Math.floor((showTotal - 1) / limit) * limit : 0;
    return Math.min(pageOffset, lastOffset);
  }

  $effect(() => {
    replaceFilters(
      {
        project: filterProject,
        statuses: [...filterStatuses],
        priorities: [...filterPriorities],
        search: searchQuery,
        sort,
        offset,
        tab: activeTab,
      },
      FILTER_DEFAULTS,
    );
  });

  $effect(() => {
    const handler = () => {
      const next = parseFilters(window.location.hash, FILTER_DEFAULTS);
      // The loaded totals belong to the filters in effect before this
      // hashchange. Snapshot whether this change touches them: a tab-only
      // switch may clamp against them now; anything else (filters changed,
      // or nothing loaded yet) keeps the restored offset and lets the
      // fetch success handler clamp against the fresh total.
      const filtersChanged =
        filterProject !== next.project ||
        filterStatuses.join(",") !== next.statuses.join(",") ||
        filterPriorities.join(",") !== next.priorities.join(",") ||
        searchQuery !== next.search ||
        sort !== next.sort;
      if (filtersChanged) totalsLoaded = false;
      if (filterProject !== next.project) filterProject = next.project;
      if (filterStatuses.join(",") !== next.statuses.join(",")) {
        filterStatuses = next.statuses;
      }
      if (filterPriorities.join(",") !== next.priorities.join(",")) {
        filterPriorities = next.priorities;
      }
      if (searchQuery !== next.search) searchQuery = next.search;
      if (sort !== next.sort) sort = next.sort;
      if (offset !== next.offset) offset = next.offset;
      if (next.tab && activeTab !== next.tab) {
        activeTab = next.tab;
        if (!filtersChanged && totalsLoaded) {
          const showTotal =
            next.tab === "assigned" ? assignedTotal : createdTotal;
          offset = clampOffset(offset, showTotal);
        }
      }
    };
    window.addEventListener("hashchange", handler);
    return () => window.removeEventListener("hashchange", handler);
  });

  $effect(() => {
    loading = true;
    error = "";
    const currentUserId = getUser()?.id;

    const baseFilters: TaskFilterParams = {
      sort,
      limit,
      offset,
    };
    if (filterProject) baseFilters.project = filterProject;
    if (filterStatuses.length) baseFilters.statuses = filterStatuses.join(",");
    if (filterPriorities.length)
      baseFilters.priorities = filterPriorities.join(",");
    if (searchQuery) baseFilters.search = searchQuery;

    // Each tab is its own server-filtered, paginated query. A single combined
    // page split client-side drops assigned tasks once the newest tasks past
    // the page cap are mostly authored-by-me rows.
    const assignedFilters: TaskFilterParams = { ...baseFilters };
    const createdFilters: TaskFilterParams = { ...baseFilters };
    if (currentUserId !== undefined) {
      assignedFilters.assignee = currentUserId;
      createdFilters.author = currentUserId;
    }

    runLatest(
      requestGuard,
      () =>
        Promise.all([
          listProjects(100, 0).then((r) => r.items),
          listTasks(assignedFilters).then((r) => ({ items: r.items, total: r.total })),
          listTasks(createdFilters).then((r) => ({ items: r.items, total: r.total })),
        ]),
      {
        onSuccess: ([projectItems, assignedRes, createdRes]) => {
          projects = projectItems;
          assignedTasks = assignedRes.items;
          assignedTotal = assignedRes.total;
          createdTasks = createdRes.items;
          createdTotal = createdRes.total;
          totalsLoaded = true;

          const showTotal = activeTab === "assigned" ? assignedTotal : createdTotal;
          const nextOffset = clampOffset(offset, showTotal);
          if (offset !== nextOffset) {
            offset = nextOffset;
          }
        },
        onError: (e) => {
          error = (e as Error).message || "Failed to load tasks";
        },
        onFinally: () => {
          loading = false;
        },
      },
    );
  });

  const shownTotal = $derived(activeTab === "assigned" ? assignedTotal : createdTotal);
</script>

<div class="mx-auto max-w-7xl space-y-4">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold">My Dashboard</h1>
      <p class="text-muted-foreground text-sm">
        Tasks assigned to or created by you
      </p>
    </div>
    <Button onclick={() => navigate("/tasks/new")}>New task</Button>
  </div>

  <div class="grid grid-cols-[1fr_280px] gap-6">
    <div class="min-w-0">
      {#if loading}
        <p class="text-muted-foreground py-8 text-center">Loading...</p>
      {:else if error}
        <p class="text-destructive py-8 text-center">{error}</p>
      {:else}
        <div class="flex border-b mb-4">
          <button
            type="button"
            onclick={() => handleTabChange("assigned")}
            class="px-4 py-2 text-sm font-medium border-b-2 -mb-px transition-colors {activeTab ===
            'assigned'
              ? 'border-primary text-foreground'
              : 'border-transparent text-muted-foreground hover:text-foreground'}"
          >
            Assigned to me ({assignedTotal})
          </button>
          <button
            type="button"
            onclick={() => handleTabChange("created")}
            class="px-4 py-2 text-sm font-medium border-b-2 -mb-px transition-colors {activeTab ===
            'created'
              ? 'border-primary text-foreground'
              : 'border-transparent text-muted-foreground hover:text-foreground'}"
          >
            Created by me ({createdTotal})
          </button>
        </div>

        {#if activeTab === "assigned"}
          <Card.Root>
            <Card.CardHeader>
              <Card.CardTitle>Assigned to me</Card.CardTitle>
              <Card.CardDescription
                >{assignedTotal} task{assignedTotal !== 1
                  ? "s"
                  : ""}</Card.CardDescription
              >
            </Card.CardHeader>
            <Card.CardContent>
              <TaskTable
                tasks={assignedTasks}
                {sort}
                onSort={handleSort}
                onTaskClick={handleTaskClick}
              />
            </Card.CardContent>
          </Card.Root>
        {:else}
          <Card.Root>
            <Card.CardHeader>
              <Card.CardTitle>Created by me</Card.CardTitle>
              <Card.CardDescription
                >{createdTotal} task{createdTotal !== 1
                  ? "s"
                  : ""}</Card.CardDescription
              >
            </Card.CardHeader>
            <Card.CardContent>
              <TaskTable
                tasks={createdTasks}
                {sort}
                onSort={handleSort}
                onTaskClick={handleTaskClick}
              />
            </Card.CardContent>
          </Card.Root>
        {/if}

        {#if shownTotal > limit}
          <div class="flex items-center justify-center gap-2 pt-4">
            <Button
              variant="outline"
              size="sm"
              disabled={offset === 0}
              onclick={() => {
                offset = Math.max(0, offset - limit);
              }}
            >
              Previous
            </Button>
            <span class="text-muted-foreground text-sm">
              Page {Math.floor(offset / limit) + 1} of {Math.ceil(
                shownTotal / limit,
              )}
            </span>
            <Button
              variant="outline"
              size="sm"
              disabled={offset + limit >= shownTotal}
              onclick={() => {
                offset = offset + limit;
              }}
            >
              Next
            </Button>
          </div>
        {/if}
      {/if}
    </div>

    <aside>
      <TaskFilters
        {projects}
        {searchQuery}
        {filterProject}
        {filterStatuses}
        {filterPriorities}
        onSearchChange={(v) => {
          searchQuery = v;
          offset = 0;
          totalsLoaded = false;
        }}
        onProjectChange={handleProjectChange}
        onStatusToggle={toggleStatus}
        onPriorityToggle={togglePriority}
        onReset={resetFilters}
      />
    </aside>
  </div>
</div>

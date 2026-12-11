package tasks_test

import (
	"fmt"
	"testing"

	"github.com/bit-issues/backend/internal/tasks"
	"github.com/bit-issues/backend/internal/users"
)

const (
	authorID   int64 = 101
	assigneeID int64 = 202
	strangerID int64 = 303
)

func policyTask() *tasks.Task {
	assignee := assigneeID
	return &tasks.Task{ID: 1, AuthorID: authorID, AssigneeID: &assignee}
}

func titleUpdate() tasks.TaskUpdate {
	v := "new title"
	return tasks.TaskUpdate{Title: &v}
}

func descriptionUpdate() tasks.TaskUpdate {
	v := "new description"
	return tasks.TaskUpdate{Description: &v}
}

func priorityUpdate(p tasks.Priority) tasks.TaskUpdate {
	return tasks.TaskUpdate{Priority: &p}
}

func statusUpdate() tasks.TaskUpdate {
	v := tasks.StatusResolved
	return tasks.TaskUpdate{Status: &v}
}

func kindUpdate() tasks.TaskUpdate {
	v := tasks.KindBug
	return tasks.TaskUpdate{Kind: &v}
}

func assigneeUpdate() tasks.TaskUpdate {
	v := strangerID
	return tasks.TaskUpdate{AssigneeID: &v}
}

func dueDateUpdate() tasks.TaskUpdate {
	v := "2030-01-02"
	return tasks.TaskUpdate{DueDate: &v}
}

func TestCanUpdateTaskPolicyMatrix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		actorID int64
		role    users.Role
		update  tasks.TaskUpdate
		want    bool
	}{
		// Identity/admin rights: full update, checked before the support exception.
		{name: "author full update", actorID: authorID, role: users.RoleUser, update: titleUpdate(), want: true},
		{name: "assignee full update", actorID: assigneeID, role: users.RoleUser, update: titleUpdate(), want: true},
		{name: "admin full update", actorID: strangerID, role: users.RoleAdmin, update: titleUpdate(), want: true},
		{
			name:    "stranger full update denied",
			actorID: strangerID,
			role:    users.RoleUser,
			update:  titleUpdate(),
			want:    false,
		},

		// Support keeps full identity rights.
		{
			name:    "support as author full update",
			actorID: authorID,
			role:    users.RoleSupport,
			update:  titleUpdate(),
			want:    true,
		},
		{
			name:    "support as assignee full update",
			actorID: assigneeID,
			role:    users.RoleSupport,
			update:  titleUpdate(),
			want:    true,
		},

		// Support as stranger: priority-only escalation is the sole exception.
		{
			name:    "support stranger priority only",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  priorityUpdate(tasks.PriorityMajor),
			want:    true,
		},
		{
			name:    "support stranger priority only with comment allowed",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  priorityUpdate(tasks.PriorityMajor),
			want:    true,
		},
		{
			name:    "support stranger title denied",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  titleUpdate(),
			want:    false,
		},
		{
			name:    "support stranger status denied",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  statusUpdate(),
			want:    false,
		},
		{
			name:    "support stranger description denied",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  descriptionUpdate(),
			want:    false,
		},
		{
			name:    "support stranger kind denied",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  kindUpdate(),
			want:    false,
		},
		{
			name:    "support stranger assignee denied",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  assigneeUpdate(),
			want:    false,
		},
		{
			name:    "support stranger due date denied",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  dueDateUpdate(),
			want:    false,
		},
		{
			name:    "support stranger empty update denied",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  tasks.TaskUpdate{},
			want:    false,
		},
		{
			name:    "support stranger priority plus title denied",
			actorID: strangerID,
			role:    users.RoleSupport,
			update:  tasks.TaskUpdate{Priority: ptrPriority(tasks.PriorityBlocker), Title: ptrString("t")},
			want:    false,
		},

		// Admin is not restricted by the support exception's field/comment rules.
		{
			name:    "admin priority only with comment",
			actorID: strangerID,
			role:    users.RoleAdmin,
			update:  priorityUpdate(tasks.PriorityTrivial),
			want:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tasks.CanUpdateTaskForTest(
				policyTask(),
				&users.User{ID: tc.actorID, Role: tc.role},
				tc.update,
			)
			if got != tc.want {
				t.Fatalf("canUpdateTask() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCanUpdateTaskInvariants(t *testing.T) {
	t.Parallel()

	// Every valid priority escalates for support-as-stranger.
	for _, p := range []tasks.Priority{
		tasks.PriorityTrivial,
		tasks.PriorityMinor,
		tasks.PriorityMajor,
		tasks.PriorityCritical,
		tasks.PriorityBlocker,
	} {
		t.Run(fmt.Sprintf("support priority %s", p), func(t *testing.T) {
			t.Parallel()

			if !tasks.CanUpdateTaskForTest(
				policyTask(),
				&users.User{ID: strangerID, Role: users.RoleSupport},
				priorityUpdate(p),
			) {
				t.Fatalf("support priority-only update %q was denied", p)
			}
		})
	}

	// A task with no assignee: only author/admin keep full rights.
	noAssignee := &tasks.Task{ID: 2, AuthorID: authorID}
	for _, tc := range []struct {
		name    string
		actorID int64
		role    users.Role
		want    bool
	}{
		{name: "former assignee denied", actorID: assigneeID, role: users.RoleUser, want: false},
		{name: "author allowed", actorID: authorID, role: users.RoleUser, want: true},
		{name: "admin allowed", actorID: strangerID, role: users.RoleAdmin, want: true},
		{name: "support stranger priority allowed", actorID: strangerID, role: users.RoleSupport, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tasks.CanUpdateTaskForTest(
				noAssignee,
				&users.User{ID: tc.actorID, Role: tc.role},
				priorityUpdate(tasks.PriorityMajor),
			)
			if got != tc.want {
				t.Fatalf("canUpdateTask() = %v, want %v", got, tc.want)
			}
		})
	}

	// Non-positive actor and unknown role never grant access.
	for _, tc := range []struct {
		name    string
		actorID int64
		role    users.Role
	}{
		{name: "zero actor as admin", actorID: 0, role: users.RoleAdmin},
		{name: "negative actor as author id", actorID: -1, role: users.RoleUser},
		{name: "unknown role stranger", actorID: strangerID, role: users.Role("moderator")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tasks.CanUpdateTaskForTest(
				policyTask(),
				&users.User{ID: tc.actorID, Role: tc.role},
				titleUpdate(),
			) {
				t.Fatal("canUpdateTask() granted access, want denied")
			}
		})
	}

	// A nil user is always denied.
	if tasks.CanUpdateTaskForTest(policyTask(), nil, titleUpdate()) {
		t.Fatal("canUpdateTask() granted access to nil user, want denied")
	}
}

func ptrString(v string) *string                   { return &v }
func ptrPriority(v tasks.Priority) *tasks.Priority { return &v }

func TestCanDeleteTaskPolicyMatrix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		actorID int64
		role    users.Role
		want    bool
	}{
		{name: "author full delete", actorID: authorID, role: users.RoleUser, want: true},
		{name: "assignee delete denied", actorID: assigneeID, role: users.RoleUser, want: false},
		{name: "admin full delete", actorID: strangerID, role: users.RoleAdmin, want: true},
		{name: "stranger delete denied", actorID: strangerID, role: users.RoleUser, want: false},
		{name: "support as author keeps delete", actorID: authorID, role: users.RoleSupport, want: true},
		{name: "support as assignee denied", actorID: assigneeID, role: users.RoleSupport, want: false},
		{name: "support stranger denied", actorID: strangerID, role: users.RoleSupport, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tasks.CanDeleteTaskForTest(policyTask(), &users.User{ID: tc.actorID, Role: tc.role})
			if got != tc.want {
				t.Fatalf("canDeleteTask() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCanDeleteTaskInvariants(t *testing.T) {
	t.Parallel()

	noAssignee := &tasks.Task{ID: 2, AuthorID: authorID}
	for _, tc := range []struct {
		name    string
		actorID int64
		role    users.Role
		want    bool
	}{
		{name: "former assignee denied", actorID: assigneeID, role: users.RoleUser, want: false},
		{name: "author allowed", actorID: authorID, role: users.RoleUser, want: true},
		{name: "admin allowed", actorID: strangerID, role: users.RoleAdmin, want: true},
		{name: "support stranger denied", actorID: strangerID, role: users.RoleSupport, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tasks.CanDeleteTaskForTest(noAssignee, &users.User{ID: tc.actorID, Role: tc.role})
			if got != tc.want {
				t.Fatalf("canDeleteTask() = %v, want %v", got, tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name string
		user *users.User
	}{
		{name: "nil user", user: nil},
		{name: "zero id as admin", user: &users.User{ID: 0, Role: users.RoleAdmin}},
		{name: "negative id as author", user: &users.User{ID: -1, Role: users.RoleUser}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tasks.CanDeleteTaskForTest(policyTask(), tc.user) {
				t.Fatal("canDeleteTask() granted access, want denied")
			}
		})
	}
}

func TestAssigneeGuard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		task      *tasks.Task
		user      *users.User
		update    tasks.TaskUpdate
		wantID    int64
		wantGuard bool
	}{
		{
			name:      "assignee full update is guarded",
			task:      policyTask(),
			user:      &users.User{ID: assigneeID, Role: users.RoleUser},
			update:    titleUpdate(),
			wantID:    assigneeID,
			wantGuard: true,
		},
		{
			name:      "author is not guarded",
			task:      policyTask(),
			user:      &users.User{ID: authorID, Role: users.RoleUser},
			update:    titleUpdate(),
			wantID:    0,
			wantGuard: false,
		},
		{
			name:      "admin is not guarded",
			task:      policyTask(),
			user:      &users.User{ID: strangerID, Role: users.RoleAdmin},
			update:    titleUpdate(),
			wantID:    0,
			wantGuard: false,
		},
		{
			name:      "support assignee priority-only is not guarded",
			task:      policyTask(),
			user:      &users.User{ID: assigneeID, Role: users.RoleSupport},
			update:    priorityUpdate(tasks.PriorityMajor),
			wantID:    0,
			wantGuard: false,
		},
		{
			name:      "support assignee full update is guarded",
			task:      policyTask(),
			user:      &users.User{ID: assigneeID, Role: users.RoleSupport},
			update:    titleUpdate(),
			wantID:    assigneeID,
			wantGuard: true,
		},
		{
			name:      "non-assignee is not guarded",
			task:      policyTask(),
			user:      &users.User{ID: strangerID, Role: users.RoleUser},
			update:    titleUpdate(),
			wantID:    0,
			wantGuard: false,
		},
		{
			name:      "task without assignee is not guarded",
			task:      &tasks.Task{ID: 2, AuthorID: authorID},
			user:      &users.User{ID: assigneeID, Role: users.RoleUser},
			update:    titleUpdate(),
			wantID:    0,
			wantGuard: false,
		},
		{
			name:      "nil user is not guarded",
			task:      policyTask(),
			user:      nil,
			update:    titleUpdate(),
			wantID:    0,
			wantGuard: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			gotID, gotGuard := tasks.AssigneeGuardForTest(tc.task, tc.user, tc.update)
			if gotGuard != tc.wantGuard {
				t.Fatalf("assigneeGuard() enforce = %v, want %v", gotGuard, tc.wantGuard)
			}
			if gotID != tc.wantID {
				t.Fatalf("assigneeGuard() id = %d, want %d", gotID, tc.wantID)
			}
		})
	}
}

func ptrInt64(v int64) *int64                { return &v }
func ptrStatus(v tasks.Status) *tasks.Status { return &v }
func ptrKind(v tasks.Kind) *tasks.Kind       { return &v }

func TestDropUnchangedRestrictedFields(t *testing.T) {
	t.Parallel()

	assignee := assigneeID
	dueDate := "2030-01-02"
	stored := &tasks.Task{
		ID:          1,
		Title:       "original title",
		Description: "original description",
		Priority:    tasks.PriorityMinor,
		Status:      tasks.StatusOpen,
		Kind:        tasks.KindBug,
		AuthorID:    authorID,
		AssigneeID:  &assignee,
		DueDate:     &dueDate,
	}

	fullForm := func() tasks.TaskUpdate {
		return tasks.TaskUpdate{
			Title:       ptrString("original title"),
			Description: ptrString("original description"),
			Priority:    ptrPriority(tasks.PriorityMajor),
			Status:      ptrStatus(tasks.StatusOpen),
			Kind:        ptrKind(tasks.KindBug),
			AssigneeID:  ptrInt64(assigneeID),
			DueDate:     ptrString("2030-01-02"),
		}
	}

	t.Run("full form payload with only priority changed", func(t *testing.T) {
		t.Parallel()

		got := tasks.DropUnchangedRestrictedFieldsForTest(stored, fullForm())
		if got.Title != nil || got.Description != nil || got.Status != nil ||
			got.Kind != nil || got.AssigneeID != nil || got.DueDate != nil {
			t.Fatalf("restricted fields were not dropped: %+v", got)
		}
		if got.Priority == nil || *got.Priority != tasks.PriorityMajor {
			t.Fatalf("priority = %v, want Major", got.Priority)
		}
	})

	t.Run("changed restricted fields are kept", func(t *testing.T) {
		t.Parallel()

		in := tasks.TaskUpdate{
			Title:       ptrString("new title"),
			Description: ptrString("new description"),
			Status:      ptrStatus(tasks.StatusResolved),
			Kind:        ptrKind(tasks.KindTask),
			AssigneeID:  ptrInt64(strangerID),
			DueDate:     ptrString("2031-01-02"),
		}

		got := tasks.DropUnchangedRestrictedFieldsForTest(stored, in)
		if got.Title == nil || got.Description == nil || got.Status == nil ||
			got.Kind == nil || got.AssigneeID == nil || got.DueDate == nil {
			t.Fatalf("changed restricted fields were dropped: %+v", got)
		}
	})

	t.Run("clear values match empty stored fields", func(t *testing.T) {
		t.Parallel()

		noExtras := &tasks.Task{ID: 2, Title: "title"}
		in := tasks.TaskUpdate{
			Title:       ptrString("title"),
			Description: ptrString(""),
			AssigneeID:  ptrInt64(0),
			DueDate:     ptrString(""),
		}

		got := tasks.DropUnchangedRestrictedFieldsForTest(noExtras, in)
		if !got.IsEmpty() {
			t.Fatalf("clear values were not dropped: %+v", got)
		}
	})

	t.Run("priority is kept even when unchanged", func(t *testing.T) {
		t.Parallel()

		got := tasks.DropUnchangedRestrictedFieldsForTest(
			stored,
			tasks.TaskUpdate{Priority: ptrPriority(tasks.PriorityMinor)},
		)
		if got.Priority == nil {
			t.Fatal("unchanged priority was dropped")
		}
	})

	t.Run("form-trimmed title and description are treated as unchanged", func(t *testing.T) {
		t.Parallel()

		whitespace := &tasks.Task{
			ID:          3,
			Title:       "  original title  ",
			Description: "original description\n",
			Priority:    tasks.PriorityMinor,
			Status:      tasks.StatusOpen,
			Kind:        tasks.KindBug,
		}
		in := tasks.TaskUpdate{
			Title:       ptrString("original title"),
			Description: ptrString("original description"),
			Priority:    ptrPriority(tasks.PriorityMajor),
			Status:      ptrStatus(tasks.StatusOpen),
			Kind:        ptrKind(tasks.KindBug),
		}

		got := tasks.DropUnchangedRestrictedFieldsForTest(whitespace, in)
		if got.Title != nil || got.Description != nil || got.Status != nil || got.Kind != nil {
			t.Fatalf("trimmed fields were not dropped: %+v", got)
		}
		user := &users.User{ID: strangerID, Role: users.RoleSupport}
		if !tasks.CanUpdateTaskForTest(whitespace, user, got) {
			t.Fatal("support stranger was denied a priority-only save on a whitespace-bearing task")
		}
	})

	t.Run("a real title change survives trimming", func(t *testing.T) {
		t.Parallel()

		whitespace := &tasks.Task{ID: 4, Title: "  original title  "}
		got := tasks.DropUnchangedRestrictedFieldsForTest(
			whitespace,
			tasks.TaskUpdate{Title: ptrString("different title")},
		)
		if got.Title == nil {
			t.Fatal("changed title was dropped after trim normalization")
		}
	})

	t.Run("support stranger stays denied after a title change", func(t *testing.T) {
		t.Parallel()

		in := tasks.TaskUpdate{
			Title:    ptrString("new title"),
			Priority: ptrPriority(tasks.PriorityMajor),
		}
		sanitized := tasks.DropUnchangedRestrictedFieldsForTest(stored, in)
		user := &users.User{ID: strangerID, Role: users.RoleSupport}
		if tasks.CanUpdateTaskForTest(stored, user, sanitized) {
			t.Fatal("support stranger was allowed after changing the title")
		}
	})

	t.Run("support stranger may apply the sanitized full-form update", func(t *testing.T) {
		t.Parallel()

		sanitized := tasks.DropUnchangedRestrictedFieldsForTest(stored, fullForm())
		user := &users.User{ID: strangerID, Role: users.RoleSupport}
		if !tasks.CanUpdateTaskForTest(stored, user, sanitized) {
			t.Fatal("support stranger was denied after sanitization")
		}
	})
}

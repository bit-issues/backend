# Changelog

All notable changes to BitIssues are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/) conventions.

## [Unreleased]

### Maintenance

- **Framework upgrade** — migrated to Fiber v3 and `bun` `int64` handling; building from source now requires Go 1.26 or later

## [0.22.1] - 2026-12-24

### New Features

- **Bitbucket OAuth card visibility** — the OAuth status endpoint now reports `configured` (`true` only when the Bitbucket client credentials are set); when the client is not configured the admin settings card is hidden instead of showing a disconnected state that cannot be connected

## [0.22.0] - 2026-12-16

### New Features

- **Support role** — new `support` user role alongside `admin` and `user`; admins can assign it from the users page. Support users who are neither the task author nor the assignee may only escalate task priority (other field changes are rejected with 403); authors and assignees retain full edit rights, and task deletion remains limited to admins and authors

## [0.21.1] - 2026-12-06

### New Features

- **Expanded text limits** — comment content, task descriptions, and task update notes now accept up to 65,535 characters (previously 10,000); project names and repository URLs are validated against their 255- and 512-character database limits

## [0.21.0] - 2026-11-29

### Bug Fixes

- **Markdown rendering** — task comments and descriptions now honor soft line breaks and use improved prose typography

## [0.20.0] - 2026-11-27

### New Features

- **Live comment stream** — open task pages subscribe to the authenticated `/api/v1/events/stream` Server-Sent Events feed and refetch affected resources when comment, task, or attachment changes arrive; the heartbeat and dead-connection interval is configurable via `EVENTS__HEARTBEAT_INTERVAL` (default `15s`)

## [0.19.0] - 2026-11-19

### New Features

- **Task change history** — a per-task activity feed at `/api/v1/tasks/:slug/:number/feed` merges field-level changes, comments, and attachment events into one newest-first timeline

## [0.18.1] - 2026-11-08

### New Features

- **URL-persisted task filters** — filter state on dashboards and project task lists is stored in the URL, so filtered views survive reloads and can be shared

## [0.18.0] - 2026-11-06

### New Features

- **Per-project Bitbucket webhook management** — admins can register and unregister Bitbucket push hooks from a project's admin settings page; requires the Bitbucket OAuth connection, `BITBUCKET__CALLBACK_URL`, and `WEBHOOKS__SECRET`

## [0.17.0] - 2026-11-01

### New Features

- **Project-qualified commit references** — commit messages can target a task in another project with `fixes <project-slug>#<number>` (for example `fixes resto-web#13`) in addition to bare `#13` references

## [0.16.0] - 2026-09-21

### New Features

- **Bitbucket OAuth connection** — connect, view status, and disconnect a Bitbucket workspace from the admin settings page, with encrypted storage of access and refresh tokens at rest

## [0.15.3] - 2026-08-27

### Bug Fixes

- **Webhook signature header fallback** — webhook handler now accepts both `X-Hub-Signature` and `X-Hub-Signature-256` headers, improving compatibility with different Bitbucket webhook configurations

## [0.15.2] - 2026-08-21

### Bug Fixes

- **Project task pagination** — fixed a race in task pagination on the project view that could drop or duplicate rows

## [0.15.1] - 2026-08-12

### Bug Fixes

- **Task form project dropdown** — fixed missing projects in the project selector when creating a task

## [0.15.0] - 2026-08-10

### New Features

- **Inline attachment images** — image attachments can be viewed inline in the task UI

## [0.14.3] - 2026-08-06

### New Features

- **Swagger API docs** — added OpenAPI annotations for all endpoints; the API reference is served at `/api/v1/docs`

## [0.14.2] - 2026-08-03

### New Features

- **Security settings page** — password change moved from the profile page into a dedicated security settings page

## [0.14.1] - 2026-07-30

### Bug Fixes

- **Task creation** — fixed an "Invalid task ID" error when creating a task from the frontend

## [0.14.0] - 2026-07-29

### New Features

- **Configurable commit action keywords** — the keywords that trigger task status transitions in commit messages (`fixes`, `closes`, `blocks`, …) are now configurable via `COMMITREF__ACTION_KEYWORDS`

## [0.13.0] - 2026-07-27

### New Features

- **Short task URLs** — task pages moved from `/tasks/:id` to `/task/:slug/:number` (e.g. `/task/resto-web/13`)

### Breaking Changes

- Old `/tasks/:id` URLs no longer resolve

## [0.12.3] - 2026-07-24

### Bug Fixes

- **Project task filters** — fixed an infinite update loop in project task filtering
- **Task breadcrumb** — opening a project from task breadcrumbs now opens in a new tab

## [0.12.2] - 2026-07-21

### New Features

- **Persisted filter state** — task filter state is now preserved across navigation via a shared store

## [0.12.1] - 2026-07-18

### New Features

- **Additional commit action keywords** — expanded the default keyword set that transitions task statuses from commit messages

## [0.12.0] - 2026-07-14

### New Features

- **Passkey (WebAuthn) login** — added passwordless WebAuthn/passkey authentication with platform authenticators (fingerprint, Face ID, security keys)

## [0.11.1] - 2026-07-09

### New Features

- **Linked task titles** — task titles in lists are now links to the task page

## [0.11.0] - 2026-07-08

### New Features

- **Task full-text search** — added full-text search across tasks

## [0.10.0] - 2026-06-30

### New Features

- **Single-task lookups** — added lookup endpoints by user email, project repository URL, and project + task number
- **Bitbucket webhooks** — added a webhook module; commit messages can transition task statuses, with the handler wired into the push endpoint

## [0.9.0] - 2026-06-24

### New Features

- **Project search** — added search support for projects

## [0.8.0] - 2026-06-22

### New Features

- **Full frontend rewrite (Svelte)** — replaced the placeholder UI with a complete Svelte application: auth and app shell, projects, tasks and dashboards (read-only first, then full task CRUD), comments and attachments UI, review fixes, recent-projects restore, and the admin moderation UI

## [0.7.1] - 2026-06-04

### Bug Fixes

- **Inline status list** — fixed the inline status list rendering in the web UI

## [0.7.0] - 2026-06-03

### New Features

- **Configurable task statuses** — added a statuses module for task lifecycle states

### Bug Fixes

- **Down migration** — fixed a broken down migration

## [0.6.0] - 2026-06-03

### New Features

- **Task sorting** — added sort support to the task list in the web UI

## [0.5.0] - 2026-06-03

### New Features

- **Auto-linked changesets** — commit hashes in task text are auto-linked in the web UI
- **Local development** — added a `docker-compose.yml` for a local MariaDB + MinIO + backend stack

### Maintenance

- **Storage flag parsing** — improved flag parsing in the storage module

## [0.4.0] - 2026-06-02

### New Features

- **Status change with comment** — changing a task's status can now include a comment in the same action

## [0.3.1] - 2026-06-01

### New Features

- **Colorized labels** — task labels are colorized in the web UI

## [0.3.0] - 2026-05-31

### New Features

- **Task status filter** — added a status filter to the web task list

## [0.2.0] - 2026-05-29

### New Features

- **Importer attachments** — the Bitbucket importer now imports issue attachments

## [0.1.0] - 2026-05-29

### New Features

- **Refresh tokens** — JWT refresh tokens are now supported alongside access tokens

### Maintenance

- **README** — added the initial project README

## [0.0.1] - 2026-05-27

### New Features

- **Core application** — initial release: users and JWT auth, projects with slug routing, tasks (including `kind` field) with pagination, comments, file attachments via S3 presigned URLs, and a Bitbucket JSON import command. The frontend ships as a placeholder page

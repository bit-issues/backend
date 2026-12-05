package tasks

import "github.com/bit-issues/backend/internal/users"

// NewTaskImportForTest exposes newTaskImport to the external test package.
var NewTaskImportForTest = newTaskImport

// CanUpdateTaskForTest exposes canUpdateTask to the external test package
// without expanding the production API (white-box access via export_test.go).
func CanUpdateTaskForTest(task *Task, user *users.User, update TaskUpdate) bool {
	return canUpdateTask(task, user, update)
}

// CanDeleteTaskForTest exposes canDeleteTask to the external test package.
func CanDeleteTaskForTest(task *Task, user *users.User) bool {
	return canDeleteTask(task, user)
}

// AssigneeGuardForTest exposes assigneeGuard to the external test package.
func AssigneeGuardForTest(task *Task, user *users.User, update TaskUpdate) (int64, bool) {
	guard := assigneeGuard(task, user, update)
	if guard == nil {
		return 0, false
	}

	return guard.assigneeID, true
}

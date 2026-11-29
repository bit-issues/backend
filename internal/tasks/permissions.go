package tasks

import "github.com/bit-issues/backend/internal/users"

// canUpdateTask reports whether user may apply update to task. Identity
// rights (author, assignee, admin) grant full updates and are checked first;
// support acting as a stranger may only escalate priority.
func canUpdateTask(task *Task, user *users.User, update TaskUpdate) bool {
	if user == nil || user.ID <= 0 {
		return false
	}

	if user.Role == users.RoleAdmin ||
		user.ID == task.AuthorID ||
		(task.AssigneeID != nil && user.ID == *task.AssigneeID) {
		return true
	}

	if user.Role == users.RoleSupport && isPriorityOnlyUpdate(update) {
		return true
	}

	return false
}

// canDeleteTask reports whether user may delete task. Only admin and author
// identity rights grant deletion; support gains no extra right by role, so
// support-as-author is allowed while support-as-assignee is denied.
func canDeleteTask(task *Task, user *users.User) bool {
	if user == nil || user.ID <= 0 {
		return false
	}

	return user.Role == users.RoleAdmin || user.ID == task.AuthorID
}

// isPriorityOnlyUpdate reports whether update sets only Priority, leaving
// every other TaskUpdate field untouched.
func isPriorityOnlyUpdate(update TaskUpdate) bool {
	return update.Priority != nil &&
		update.Title == nil &&
		update.Description == nil &&
		update.Status == nil &&
		update.Kind == nil &&
		update.AssigneeID == nil &&
		update.DueDate == nil
}

package tasks

import (
	"strings"

	"github.com/bit-issues/backend/internal/users"
)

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

// dropUnchangedRestrictedFields clears restricted fields that already match
// the persisted task. A full-form update from a support user is then reduced
// to its actual changes; fields that differ are kept and still denied by the
// policy check. Priority is never cleared. Title and description are compared
// after trimming, because the edit form trims them on submit.
func dropUnchangedRestrictedFields(task *Task, update TaskUpdate) TaskUpdate {
	if update.Title != nil && strings.TrimSpace(*update.Title) == strings.TrimSpace(task.Title) {
		update.Title = nil
	}
	if update.Description != nil && strings.TrimSpace(*update.Description) == strings.TrimSpace(task.Description) {
		update.Description = nil
	}
	if update.Status != nil && *update.Status == task.Status {
		update.Status = nil
	}
	if update.Kind != nil && *update.Kind == task.Kind {
		update.Kind = nil
	}
	if update.AssigneeID != nil && matchesAssigneeUpdate(*update.AssigneeID, task.AssigneeID) {
		update.AssigneeID = nil
	}
	if update.DueDate != nil && matchesDueDateUpdate(*update.DueDate, task.DueDate) {
		update.DueDate = nil
	}

	return update
}

// matchesAssigneeUpdate reports whether a submitted assignee leaves the
// persisted assignee unchanged; zero means "clear" and matches a nil assignee.
func matchesAssigneeUpdate(submitted int64, stored *int64) bool {
	if submitted == 0 {
		return stored == nil
	}

	return stored != nil && *stored == submitted
}

// matchesDueDateUpdate reports whether a submitted due date leaves the
// persisted due date unchanged; an empty string means "clear".
func matchesDueDateUpdate(submitted string, stored *string) bool {
	if submitted == "" {
		return stored == nil || *stored == ""
	}

	return stored != nil && *stored == submitted
}

// updateGuard ties a write to the assignee that authorized it. A nil guard
// means the write is not constrained by the assignee.
type updateGuard struct {
	assigneeID int64
}

// assigneeGuard returns the guard a write must observe, or nil when the
// assignee does not constrain it. A guard is needed only when the assignee
// identity is the sole basis for the grant: author and admin rights do not
// depend on the assignee, and support-as-stranger priority updates are granted
// by role.
func assigneeGuard(task *Task, user *users.User, update TaskUpdate) *updateGuard {
	if user == nil || user.ID <= 0 ||
		task.AssigneeID == nil || user.ID != *task.AssigneeID {
		return nil
	}

	if user.Role == users.RoleAdmin || user.ID == task.AuthorID {
		return nil
	}

	if user.Role == users.RoleSupport && isPriorityOnlyUpdate(update) {
		return nil
	}

	return &updateGuard{assigneeID: *task.AssigneeID}
}

package tasks

import (
	"context"
	"fmt"

	"github.com/bit-issues/backend/internal/events"
	"github.com/bit-issues/backend/internal/projects"
	"github.com/bit-issues/backend/internal/users"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Service implements the business logic for task management. After a
// repository mutation commits, the service publishes an operation describing
// the written values; history and other consumers subscribe to those events.
type Service struct {
	tasks       *Repository
	projectsSvc *projects.Service
	hub         *events.Hub
}

// NewService creates a new Service instance with the given dependencies.
func NewService(repo *Repository, projectsSvc *projects.Service, hub *events.Hub) *Service {
	return &Service{
		tasks:       repo,
		projectsSvc: projectsSvc,
		hub:         hub,
	}
}

// Create validates input and creates a new task with an auto-generated number,
// publishing the creation operation after the write commits.
func (s *Service) Create(ctx context.Context, input TaskInput) (*Task, error) {
	if err := input.Validate(); err != nil {
		return nil, fmt.Errorf("invalid task input: %w", err)
	}

	exists, err := s.projectsSvc.Exists(ctx, input.ProjectSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to verify project: %w", err)
	}
	if !exists {
		return nil, ErrProjectNotFound
	}

	task, err := s.tasks.Create(ctx, input)
	if err != nil {
		return nil, err
	}

	s.publishCreated(task)
	return task, nil
}

// Import creates a task with explicit number, timestamps, and kind for import.
// Imported tasks are silent: they produce neither history rows nor stream
// events. Bypasses auto-number generation and allows preserving original
// metadata.
func (s *Service) Import(
	ctx context.Context,
	input Task,
) (*Task, error) {
	return s.tasks.Import(ctx, input)
}

// Exists checks if a task with the given ID exists.
func (s *Service) Exists(ctx context.Context, id int64) (bool, error) {
	return s.tasks.Exists(ctx, id)
}

// GetByID retrieves a task by its global ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Task, error) {
	return s.tasks.GetByID(ctx, id)
}

// GetByProjectAndNumber retrieves a task by its project slug and number.
func (s *Service) GetByProjectAndNumber(ctx context.Context, projectSlug string, number int) (*Task, error) {
	return s.tasks.GetByProjectAndNumber(ctx, projectSlug, number)
}

// List retrieves tasks with filtering, sorting, and pagination.
// Returns the list of tasks and the total count matching the filter.
func (s *Service) List(
	ctx context.Context,
	filter TaskFilter,
	sort string,
	pagination *Pagination,
) ([]Task, int, error) {
	return s.tasks.List(ctx, filter, sort, pagination)
}

// Update modifies an existing task with the provided data and publishes the
// applied changes. Returns the updated task or an error if not found,
// validation fails, or the actor lacks permission.
func (s *Service) Update(
	ctx context.Context,
	id int64,
	update TaskUpdate,
	user *users.User,
) (*Task, error) {
	if update.IsEmpty() {
		return nil, fmt.Errorf("%w: no update data provided", ErrValidationFailed)
	}

	if err := update.Validate(); err != nil {
		return nil, fmt.Errorf("invalid task update: %w", err)
	}

	if user == nil || user.ID <= 0 {
		return nil, fmt.Errorf("%w: actor_id must be positive", ErrValidationFailed)
	}

	// Resolve the task before the policy check so unknown ids keep returning 404.
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// A support user outside the author/assignee roles only escalates priority.
	// Drop form fields that match the stored task so a full-form save reduces
	// to the actual change; a real change to a restricted field stays denied.
	if user.Role == users.RoleSupport &&
		user.ID != task.AuthorID &&
		(task.AssigneeID == nil || user.ID != *task.AssigneeID) {
		update = dropUnchangedRestrictedFields(task, update)
	}

	if !canUpdateTask(task, user, update) {
		return nil, ErrUnauthorized
	}

	updated, err := s.tasks.Update(ctx, id, update, assigneeGuard(task, user, update))
	if err != nil {
		return nil, err
	}

	s.publishUpdated(updated, user.ID)

	return updated, nil
}

// Delete soft-deletes a task after checking the caller may delete it.
func (s *Service) Delete(ctx context.Context, id int64, user *users.User) error {
	// Resolve the task before the policy check so unknown ids keep returning 404.
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if !canDeleteTask(task, user) {
		return ErrUnauthorized
	}

	return s.tasks.Delete(ctx, id)
}

package tasks

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/bit-issues/backend/internal/attachments"
	"github.com/bit-issues/backend/internal/comments"
	"github.com/bit-issues/backend/internal/feed"
	"github.com/bit-issues/backend/internal/projects"
	"github.com/bit-issues/backend/internal/server/dto"
	"github.com/bit-issues/backend/internal/server/middlewares/jwtauth"
	"github.com/bit-issues/backend/internal/tasks"
	"github.com/bit-issues/backend/internal/users"
	clientgo "github.com/bit-issues/client-go"
	"github.com/go-core-fx/fiberfx/handler"
	"github.com/go-core-fx/fiberfx/validation"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

// Handler handles HTTP requests for task-related endpoints.
type Handler struct {
	handler.Base

	tasksSvc       *tasks.Service
	feedSvc        *feed.Service
	commentsSvc    *comments.Service
	attachmentsSvc *attachments.Service
	usersSvc       *users.Service
	projectsSvc    *projects.Service

	logger *zap.Logger
}

// NewHandler creates a new Handler instance with the given dependencies.
func NewHandler(
	tasksSvc *tasks.Service,
	feedSvc *feed.Service,
	commentsSvc *comments.Service,
	attachmentsSvc *attachments.Service,
	usersSvc *users.Service,
	projectsSvc *projects.Service,
	logger *zap.Logger,
	validate *validator.Validate,
) handler.Handler {
	return &Handler{
		Base: handler.Base{Validator: validate},

		tasksSvc:       tasksSvc,
		feedSvc:        feedSvc,
		commentsSvc:    commentsSvc,
		attachmentsSvc: attachmentsSvc,
		usersSvc:       usersSvc,
		projectsSvc:    projectsSvc,

		logger: logger,
	}
}

// Register sets up the task routes on the given router.
// Routes are organized with appropriate middleware for authentication
// and authorization based on the operation.
func (h *Handler) Register(r fiber.Router) {
	// Public routes (authenticated users only)
	tasks := r.Group(
		"/tasks",
		h.errorsHandler,
	)

	tasks.Get("/", h.list)
	tasks.Get("/me", h.myTasks)
	tasks.Get("/:id", h.get)
	tasks.Get("/:slug/:number", h.getByProjectAndNumber)
	tasks.Get("/:slug/:number/feed", h.feed)
	tasks.Post("/",
		validation.DecorateWithBodyEx(h.Validator, h.post),
	)
	tasks.Patch("/:id",
		validation.DecorateWithBodyEx(h.Validator, h.patch),
	)
	tasks.Delete("/:id", h.delete)

	comments := tasks.Group("/:task_id/comments")
	comments.Post("/",
		validation.DecorateWithBodyEx(h.Validator, h.createComment),
	)
	comments.Put("/:id",
		validation.DecorateWithBodyEx(h.Validator, h.updateComment),
	)
	comments.Delete("/:id", h.deleteComment)

	attachments := tasks.Group("/:task_id/attachments")
	attachments.Post("/", validation.DecorateWithBodyEx(h.Validator, h.attachmentInitUpload))
	attachments.Put("/:id/confirm", h.attachmentConfirmUpload)
	attachments.Get("/:id/download", h.attachmentGetDownloadURL)
	attachments.Delete("/:id", h.attachmentDelete)
}

//	@Summary		List all tasks
//	@Description	Returns a paginated list of tasks with optional filtering.
//	@Tags			Tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			limit		query		int			false	"Page limit (max 100)"	default(20)
//	@Param			offset		query		int			false	"Page offset"			default(0)
//	@Param			project		query		string		false	"Filter by project slug"
//	@Param			author		query		int64		false	"Filter by author ID"
//	@Param			assignee	query		int64		false	"Filter by assignee ID"
//	@Param			statuses	query		[]string	false	"Filter by status (comma-separated)"
//	@Param			priorities	query		[]string	false	"Filter by priority (comma-separated)"
//	@Param			search		query		string		false	"Full-text search across title and description"
//	@Param			sort		query		string		false	"Sort field (e.g., created_at, -priority)"	default(created_at)
//	@Success		200			{object}	clientgo.TaskListResponse
//	@Failure		401			{object}	fiberfx.ErrorResponse
//	@Router			/tasks [get]
//
// list retrieves a paginated list of tasks with optional filtering.
func (h *Handler) list(c fiber.Ctx) error {
	query := new(taskListQuery)
	if err := h.QueryParserValidator(c, query); err != nil {
		return fmt.Errorf("failed to parse query: %w", err)
	}

	filter := query.toFilter()

	// Fetch tasks from service
	taskList, total, err := h.tasksSvc.List(c.RequestCtx(), filter, query.Sort, query.toPagination())
	if err != nil {
		return fmt.Errorf("failed to list tasks: %w", err)
	}

	response, err := h.prepareListResponse(c.RequestCtx(), taskList, total)
	if err != nil {
		return fmt.Errorf("failed to prepare list response: %w", err)
	}

	return c.JSON(response)
}

//	@Summary		Get task by ID
//	@Description	Returns detailed information about a specific task.
//	@Tags			Tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int64	true	"Task ID"
//	@Success		200	{object}	clientgo.TaskDetailsResponse
//	@Failure		400	{object}	fiberfx.ErrorResponse
//	@Failure		401	{object}	fiberfx.ErrorResponse
//	@Failure		404	{object}	fiberfx.ErrorResponse
//	@Router			/tasks/{id} [get]
//
// get retrieves a single task by its ID.
func (h *Handler) get(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid task ID")
	}

	// Fetch task from service
	task, err := h.tasksSvc.GetByID(c.RequestCtx(), id)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	response, err := h.prepareDetailsResponse(c.RequestCtx(), task)
	if err != nil {
		return fmt.Errorf("failed to prepare details response: %w", err)
	}

	return c.JSON(response)
}

//	@Summary		Get task by project slug and number
//	@Description	Returns detailed information about a task identified by its project slug and sequential number.
//	@Tags			Tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			slug	path		string	true	"Project slug"
//	@Param			number	path		int		true	"Task number within project"
//	@Success		200		{object}	clientgo.TaskDetailsResponse
//	@Failure		400		{object}	fiberfx.ErrorResponse
//	@Failure		401		{object}	fiberfx.ErrorResponse
//	@Failure		404		{object}	fiberfx.ErrorResponse
//	@Router			/tasks/{slug}/{number} [get]
//
// getByProjectAndNumber retrieves a single task by its project slug and sequential number.
func (h *Handler) getByProjectAndNumber(c fiber.Ctx) error {
	slug := c.Params("slug")

	number, err := strconv.ParseInt(c.Params("number"), 10, 64)
	if err != nil || number < 1 {
		return fiber.NewError(fiber.StatusBadRequest, "invalid task number")
	}

	task, err := h.tasksSvc.GetByProjectAndNumber(c.RequestCtx(), slug, int(number))
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	response, err := h.prepareDetailsResponse(c.RequestCtx(), task)
	if err != nil {
		return fmt.Errorf("failed to prepare details response: %w", err)
	}

	return c.JSON(response)
}

//	@Summary		Create a new task
//	@Description	Creates a new task in the specified project.
//	@Tags			Tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		clientgo.TaskCreateRequest	true	"Task creation data"
//	@Success		201		{object}	clientgo.TaskDetailsResponse
//	@Failure		400		{object}	fiberfx.ErrorResponse
//	@Failure		401		{object}	fiberfx.ErrorResponse
//	@Failure		404		{object}	fiberfx.ErrorResponse
//	@Router			/tasks [post]
//
// post creates a new task.
func (h *Handler) post(c fiber.Ctx, req *taskCreateRequest) error {
	// Get current user from JWT context
	user, ok := jwtauth.GetUser(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	// Convert DTO to domain input
	input := req.toTaskInput(user.ID)

	// Create task (with its history entry, atomically)
	task, err := h.tasksSvc.Create(c.RequestCtx(), input)
	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	response, err := h.prepareDetailsResponse(c.RequestCtx(), task)
	if err != nil {
		return fmt.Errorf("failed to prepare details response: %w", err)
	}

	return c.Status(fiber.StatusCreated).JSON(response)
}

//	@Summary		Update a task
//	@Description	Updates task details.
//	@Tags			Tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int64						true	"Task ID"
//	@Param			request	body		clientgo.TaskUpdateRequest	true	"Task update data"
//	@Success		200		{object}	clientgo.TaskDetailsResponse
//	@Failure		400		{object}	fiberfx.ErrorResponse
//	@Failure		401		{object}	fiberfx.ErrorResponse
//	@Failure		403		{object}	fiberfx.ErrorResponse
//	@Failure		404		{object}	fiberfx.ErrorResponse
//	@Router			/tasks/{id} [patch]
//
// patch updates an existing task.
func (h *Handler) patch(c fiber.Ctx, req *taskUpdateRequest) error {
	user, ok := jwtauth.GetUser(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid task ID")
	}

	// Convert DTO to domain update
	update := req.toTaskUpdate()

	// Update task (with its history entry, atomically)
	task, err := h.tasksSvc.Update(c.RequestCtx(), id, update, user)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	// If comment was provided, create it on the task
	if req.Comment != nil {
		if trimmed := strings.TrimSpace(*req.Comment); trimmed != "" {
			if _, commentErr := h.commentsSvc.Create(c.RequestCtx(), comments.CommentInput{
				TaskID:   id,
				AuthorID: user.ID,
				Content:  trimmed,
			}); commentErr != nil {
				h.logger.Error("failed to create comment on task update",
					zap.Int64("task_id", id), zap.Error(commentErr))
			}
		}
	}

	response, err := h.prepareDetailsResponse(c.RequestCtx(), task)
	if err != nil {
		return fmt.Errorf("failed to prepare details response: %w", err)
	}

	return c.JSON(response)
}

//	@Summary		Delete a task
//	@Description	Soft-deletes a task (preserves it in the database for audit).
//	@Tags			Tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path	int64	true	"Task ID"
//	@Success		204
//	@Failure		400	{object}	fiberfx.ErrorResponse
//	@Failure		401	{object}	fiberfx.ErrorResponse
//	@Failure		403	{object}	fiberfx.ErrorResponse
//	@Failure		404	{object}	fiberfx.ErrorResponse
//	@Router			/tasks/{id} [delete]
//
// delete soft-deletes a task.
func (h *Handler) delete(c fiber.Ctx) error {
	user, ok := jwtauth.GetUser(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid task ID")
	}

	// Delete task via service
	if delErr := h.tasksSvc.Delete(c.RequestCtx(), id, user); delErr != nil {
		return fmt.Errorf("failed to delete task: %w", delErr)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

//	@Summary		Get my tasks
//	@Description	Returns tasks assigned to or created by the authenticated user.
//	@Tags			Tasks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			limit	query		int	false	"Page limit (max 100)"	default(20)
//	@Param			offset	query		int	false	"Page offset"			default(0)
//	@Success		200		{object}	clientgo.TaskListResponse
//	@Failure		401		{object}	fiberfx.ErrorResponse
//	@Router			/tasks/me [get]
//
// myTasks retrieves tasks assigned to or created by the current user.
func (h *Handler) myTasks(c fiber.Ctx) error {
	user, ok := jwtauth.GetUser(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	query := new(taskListQuery)
	if err := h.QueryParserValidator(c, query); err != nil {
		return fmt.Errorf("failed to parse query: %w", err)
	}

	filter := query.toFilter()
	filter.UserID = &user.ID

	// Fetch tasks from service
	taskList, total, err := h.tasksSvc.List(c.RequestCtx(), filter, query.Sort, query.toPagination())
	if err != nil {
		return fmt.Errorf("failed to list tasks: %w", err)
	}

	response, err := h.prepareListResponse(c.RequestCtx(), taskList, total)
	if err != nil {
		return fmt.Errorf("failed to prepare list response: %w", err)
	}

	return c.JSON(response)
}

// fetchUsersForTasks collects unique user IDs from tasks and fetches them in a single batch call.
func (h *Handler) fetchUsersForTasks(
	ctx context.Context,
	tasks []tasks.Task,
	comments []comments.Comment,
) (map[int64]users.User, error) {
	// Collect unique user IDs
	idSet := make(map[int64]struct{})
	for _, t := range tasks {
		idSet[t.AuthorID] = struct{}{}
		if t.AssigneeID != nil {
			idSet[*t.AssigneeID] = struct{}{}
		}
	}

	for _, c := range comments {
		idSet[c.AuthorID] = struct{}{}
	}

	if len(idSet) == 0 {
		return make(map[int64]users.User), nil
	}

	// Convert set to slice
	ids := make([]int64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}

	// Batch fetch users
	usersMap, err := h.usersSvc.LookupByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}

	return usersMap, nil
}

func (h *Handler) prepareListResponse(
	ctx context.Context,
	tasks []tasks.Task,
	total int,
) (*clientgo.TaskListResponse, error) {
	// Fetch users for author and assignee enrichment
	usersMap, err := h.fetchUsersForTasks(ctx, tasks, nil)
	if err != nil {
		return nil, err
	}

	return toTaskListResponse(tasks, usersMap, total), nil
}

func (h *Handler) prepareDetailsResponse(
	ctx context.Context,
	task *tasks.Task,
) (*clientgo.TaskDetailsResponse, error) {
	commentsList, _, err := h.commentsSvc.List(
		ctx,
		comments.CommentFilter{TaskID: &task.ID, AuthorID: nil},
		comments.SortOrderCreatedAtAsc,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}

	attachmentList, err := h.attachmentsSvc.ListByTask(ctx, task.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get attachments: %w", err)
	}

	// Fetch users for author and assignee enrichment
	usersMap, err := h.fetchUsersForTasks(ctx, []tasks.Task{*task}, commentsList)
	if err != nil {
		return nil, err
	}

	// Fetch project for repo_url and other metadata
	var projectResp *clientgo.Project
	proj, err := h.projectsSvc.GetBySlug(ctx, task.ProjectSlug)
	if err != nil {
		h.logger.Warn("failed to fetch project for task", zap.String("project_slug", task.ProjectSlug), zap.Error(err))
	} else {
		projectResp = dto.ToProject(proj)
	}

	return newTaskDetailsResponse(task, usersMap, commentsList, attachmentList, projectResp), nil
}

// errorsHandler is a middleware that converts service errors to appropriate HTTP responses.
// It should be registered as the first middleware in the route group.
func (h *Handler) errorsHandler(c fiber.Ctx) error {
	err := c.Next()
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, tasks.ErrValidationFailed):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, tasks.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, tasks.ErrProjectNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, tasks.ErrUnauthorized):
		return fiber.NewError(fiber.StatusForbidden, err.Error())

	case errors.Is(err, comments.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, comments.ErrUnauthorized):
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	case errors.Is(err, comments.ErrValidationFailed):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())

	case errors.Is(err, attachments.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, attachments.ErrValidationFailed):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, attachments.ErrTaskNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, attachments.ErrUnauthorized):
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	case errors.Is(err, attachments.ErrFileTooLarge):
		return fiber.NewError(fiber.StatusRequestEntityTooLarge, err.Error())
	case errors.Is(err, attachments.ErrNotUploaded):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())

	case errors.Is(err, feed.ErrWindowTooLarge):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())

	default:
		return err
	}
}

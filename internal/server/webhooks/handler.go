package webhooks

import (
	"errors"
	"strings"

	"github.com/bit-issues/backend/internal/webhooks"
	"github.com/go-core-fx/fiberfx/handler"
	"github.com/go-core-fx/fiberfx/validation"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

type Handler struct {
	handler.Base

	webhooksSvc *webhooks.Service
	logger      *zap.Logger
}

func NewHandler(
	webhooksSvc *webhooks.Service,
	validate *validator.Validate,
	logger *zap.Logger,
) *Handler {
	return &Handler{
		Base:        handler.Base{Validator: validate},
		webhooksSvc: webhooksSvc,
		logger:      logger,
	}
}

func (h *Handler) Register(r fiber.Router) {
	r.Post(
		"/webhooks/bitbucket/push",
		h.verifyPushSignature,
		validation.DecorateWithBodyEx(h.Validator, h.handlePush),
	)
}

// verifyPushSignature verifies the BitBucket HMAC signature over the raw
// request body. It runs before DecorateWithBodyEx parses the body, so an
// unverified payload is never parsed (or acted on). The raw body stays
// available to the decorator: Fiber buffers c.BodyRaw() without consuming it.
func (h *Handler) verifyPushSignature(c fiber.Ctx) error {
	sigHeader := c.Get("X-Hub-Signature")
	if sigHeader == "" {
		sigHeader = c.Get("X-Hub-Signature-256")
	}

	if err := h.webhooksSvc.VerifyPushEvent(c.BodyRaw(), sigHeader); err != nil {
		if errors.Is(err, webhooks.ErrInvalidSignature) {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid signature")
		}
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Next()
}

//	@Summary		BitBucket push webhook
//	@Description	Receives BitBucket push event webhooks. Scans commit messages
//	@Description	for task references (e.g. "fixes #42") and transitions task status
//	@Description	or adds mention comments accordingly.
//	@Tags			Webhooks
//	@Accept			json
//	@Produce		json
//	@Param			body			body		PushEvent	true	"BitBucket push event payload"
//	@Param			X-Hub-Signature	header		string		true	"BitBucket signature header"
//	@Success		202				{object}	webhooks.ProcessResult
//	@Failure		400				{object}	fiberfx.ErrorResponse
//	@Failure		401				{object}	fiberfx.ErrorResponse
//	@Router			/webhooks/bitbucket/push [post]
//
// handlePush processes a BitBucket push event webhook. The signature was
// already verified over the raw body by verifyPushSignature and the payload
// parsed and validated by DecorateWithBodyEx.
func (h *Handler) handlePush(c fiber.Ctx, event *PushEvent) error {
	commits := toPushCommits(*event)
	repoFullName := strings.TrimSpace(event.Repository.FullName)

	h.logger.Info("received push webhook",
		zap.String("repo", repoFullName),
		zap.Int("commits", len(commits)),
	)

	result, err := h.webhooksSvc.ProcessPushEvent(c.RequestCtx(), repoFullName, commits)
	if err != nil {
		h.logger.Error("failed to process push event",
			zap.String("repo", repoFullName),
			zap.Error(err),
		)
		return fiber.NewError(fiber.StatusInternalServerError, "failed to process webhook")
	}

	return c.Status(fiber.StatusAccepted).JSON(result)
}

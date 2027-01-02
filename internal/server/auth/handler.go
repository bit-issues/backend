package auth

import (
	"errors"
	"fmt"

	"github.com/bit-issues/backend/internal/jwt"
	"github.com/bit-issues/backend/internal/server/middlewares/jwtauth"
	"github.com/bit-issues/backend/internal/users"
	clientgo "github.com/bit-issues/client-go"
	"github.com/go-core-fx/fiberfx/handler"
	"github.com/go-core-fx/fiberfx/validation"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	handler.Base

	usersSvc *users.Service
	jwtSvc   *jwt.Service
}

func NewHandler(
	usersSvc *users.Service,
	validate *validator.Validate,
	jwtSvc *jwt.Service,
) handler.Handler {
	return &Handler{
		Base:     handler.Base{Validator: validate},
		usersSvc: usersSvc,
		jwtSvc:   jwtSvc,
	}
}

func (h *Handler) Register(r fiber.Router) {
	auth := r.Group("/auth", h.errorsHandler)

	auth.Post("/register", validation.DecorateWithBodyEx(h.Validator, h.handleRegister))
	auth.Post("/login", validation.DecorateWithBodyEx(h.Validator, h.handleLogin))
	auth.Post("/refresh", validation.DecorateWithBodyEx(h.Validator, h.handleRefresh))
	auth.Post("/logout", validation.DecorateWithBodyEx(h.Validator, h.handleLogout))
	auth.Post(
		"/change-password",
		validation.DecorateWithBodyEx(h.Validator, h.handleChangePassword),
	)
}

// handleRegister handles user registration.
//
//	@Summary		Register a new user
//	@Description	Register a new user with email and password. The user will be created with status "pending" and requires admin activation.
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			request	body		clientgo.RegisterRequest	true	"Registration request"
//	@Success		201		{object}	clientgo.UserResponseDTO	"User created successfully"
//	@Failure		400		{object}	fiberfx.ErrorResponse		"Validation error"
//	@Failure		409		{object}	fiberfx.ErrorResponse		"Email already exists"
//	@Router			/auth/register [post]
func (h *Handler) handleRegister(c fiber.Ctx, req *clientgo.RegisterRequest) error {
	user, err := h.usersSvc.Register(c.RequestCtx(), users.UserInput{
		Email:    req.Email,
		Password: req.Password,
		Role:     users.RoleUser,
	})
	if err != nil {
		return fmt.Errorf("failed to register user: %w", err)
	}

	return c.Status(fiber.StatusCreated).JSON(ToUserResponseDTO(user))
}

// handleLogin handles user login.
//
//	@Summary		User login
//	@Description	Authenticate user with email and password, returns JWT token and user info.
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			request	body		clientgo.LoginRequest	true	"Login credentials"
//	@Success		200		{object}	clientgo.LoginResponse	"Login successful"
//	@Failure		401		{object}	fiberfx.ErrorResponse	"Invalid credentials"
//	@Failure		403		{object}	fiberfx.ErrorResponse	"Account not active"
//	@Router			/auth/login [post]
func (h *Handler) handleLogin(c fiber.Ctx, req *clientgo.LoginRequest) error {
	user, err := h.usersSvc.Login(c.RequestCtx(), req.Email, req.Password)
	if err != nil {
		return fmt.Errorf("failed to login user: %w", err)
	}

	accessToken, refreshToken, err := h.jwtSvc.GenerateTokenPair(c.RequestCtx(), user)
	if err != nil {
		return fmt.Errorf("failed to generate token pair: %w", err)
	}

	return c.JSON(clientgo.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         ToUserResponseDTO(user),
	})
}

// handleRefresh refreshes an access token using a refresh token.
//
//	@Summary		Refresh access token
//	@Description	Rotate the refresh token (atomically, in its token family) and return a new access token. A token already rotated by a concurrent request within the reuse grace window (e.g. another browser tab) receives a sibling pair instead of an error; hard-revoked tokens (logout, password change) and reuse after the grace window stay rejected.
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			request	body		clientgo.RefreshRequest		true	"Refresh token payload"
//	@Success		200		{object}	clientgo.RefreshResponse	"Token pair refreshed"
//	@Failure		401		{object}	fiberfx.ErrorResponse		"Invalid refresh token"
//	@Failure		403		{object}	fiberfx.ErrorResponse		"Account not active"
//	@Router			/auth/refresh [post]
func (h *Handler) handleRefresh(c fiber.Ctx, req *clientgo.RefreshRequest) error {
	userID, err := h.jwtSvc.ValidateRefreshToken(c.RequestCtx(), req.RefreshToken)
	if err != nil {
		return fmt.Errorf("failed to validate refresh token: %w", err)
	}

	user, err := h.usersSvc.GetByID(c.RequestCtx(), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "user not found")
	}

	if user.Status != users.StatusActive {
		return fiber.NewError(fiber.StatusForbidden, "user is not active")
	}

	accessToken, refreshToken, err := h.jwtSvc.RotateTokenPair(c.RequestCtx(), req.RefreshToken, user)
	if err != nil {
		return fmt.Errorf("failed to rotate token pair: %w", err)
	}

	return c.JSON(clientgo.RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// handleLogout revokes a refresh token.
//
//	@Summary		Logout
//	@Description	Invalidate a refresh token.
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			request	body	clientgo.LogoutRequest	true	"Refresh token payload"
//	@Success		204		"Refresh token revoked"
//	@Router			/auth/logout [post]
func (h *Handler) handleLogout(c fiber.Ctx, req *clientgo.LogoutRequest) error {
	if err := h.jwtSvc.RevokeRefreshToken(c.RequestCtx(), req.RefreshToken); err != nil {
		// If the token is already revoked or invalid, still return success
		if errors.Is(err, jwt.ErrRefreshTokenRevoked) || errors.Is(err, jwt.ErrInvalidToken) {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// handleChangePassword handles password change for authenticated user.
//
//	@Summary		Change password
//	@Description	Change the authenticated user's password. Requires JWT authentication.
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body	clientgo.ChangePasswordRequest	true	"New password data"
//	@Success		204		"Password changed successfully"
//	@Failure		400		{object}	fiberfx.ErrorResponse	"Validation error"
//	@Failure		401		{object}	fiberfx.ErrorResponse	"Unauthorized"
//	@Failure		403		{object}	fiberfx.ErrorResponse	"Forbidden"
//	@Router			/auth/change-password [post]
func (h *Handler) handleChangePassword(c fiber.Ctx, req *clientgo.ChangePasswordRequest) error {
	user, ok := jwtauth.GetUser(c)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	if err := h.usersSvc.ChangePassword(c.RequestCtx(), user.ID, req.OldPassword, req.NewPassword); err != nil {
		return fmt.Errorf("failed to change password: %w", err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// errorsHandler converts service errors to HTTP errors.
func (h *Handler) errorsHandler(c fiber.Ctx) error {
	err := c.Next()
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, users.ErrEmailAlreadyUsed):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.Is(err, users.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, users.ErrInvalidCredential):
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, users.ErrNotActive):
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	case errors.Is(err, users.ErrEmptyQuery):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())

	case errors.Is(err, jwt.ErrInvalidConfig):
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, jwt.ErrExpiredToken):
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, jwt.ErrInvalidToken):
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, jwt.ErrRefreshTokenRevoked):
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())

	default:
		return err
	}
}

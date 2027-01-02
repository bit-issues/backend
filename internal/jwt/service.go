package jwt

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/bit-issues/backend/internal/users"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const refreshTokenBytes = 32

// Service handles JWT token operations.
type Service struct {
	config      Config
	refreshRepo *Repository
}

// NewService creates and initializes a new JWT service.
func NewService(config Config, refreshRepo *Repository) *Service {
	return &Service{
		config:      config,
		refreshRepo: refreshRepo,
	}
}

// GenerateTokenPair creates a new access token and refresh token pair. The
// refresh token starts a new token family for this login session.
func (s *Service) GenerateTokenPair(ctx context.Context, user *users.User) (string, string, error) {
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.generateRefreshToken(ctx, user.ID, uuid.New().String())
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *Service) generateAccessToken(user *users.User) (string, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.config.Issuer,
			Subject:   strconv.FormatInt(user.ID, 10),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.config.AccessTTL)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
		UserID: user.ID,
		Role:   user.Role,
		Status: user.Status,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.Secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates and parses a JWT token.
// Returns the claims if valid, or an error if invalid/expired.
func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		new(Claims),
		func(_ *jwt.Token) (any, error) {
			return []byte(s.config.Secret), nil
		},
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithIssuer(s.config.Issuer),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// GenerateRefreshToken creates an opaque random refresh token, stores its hash in the database,
// and returns the raw token string. It starts a new token family; rotation
// paths mint successors into the presented token's family instead.
func (s *Service) GenerateRefreshToken(ctx context.Context, userID int64) (string, error) {
	return s.generateRefreshToken(ctx, userID, uuid.New().String())
}

func (s *Service) generateRefreshToken(ctx context.Context, userID int64, familyID string) (string, error) {
	raw := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	rawToken := hex.EncodeToString(raw)
	hash := sha256Hex(rawToken)

	if err := s.refreshRepo.Create(ctx, userID, hash, familyID, time.Now().Add(s.config.RefreshTTL)); err != nil {
		return "", fmt.Errorf("failed to store refresh token: %w", err)
	}

	return rawToken, nil
}

// ValidateRefreshToken validates a raw refresh token. Returns the user ID if valid.
func (s *Service) ValidateRefreshToken(ctx context.Context, rawToken string) (int64, error) {
	hash := sha256Hex(rawToken)

	model, err := s.refreshRepo.FindByHash(ctx, hash)
	if err != nil {
		return 0, err
	}
	if model == nil {
		return 0, ErrInvalidToken
	}
	if model.Revoked {
		return 0, ErrRefreshTokenRevoked
	}
	if time.Now().After(model.ExpiresAt) {
		return 0, ErrExpiredToken
	}

	return model.UserID, nil
}

// RevokeRefreshToken revokes a raw refresh token.
func (s *Service) RevokeRefreshToken(ctx context.Context, rawToken string) error {
	hash := sha256Hex(rawToken)
	return s.refreshRepo.RevokeByHash(ctx, hash)
}

// RotateTokenPair atomically revokes the presented refresh token in favor
// of a successor in the same family and returns a new access/refresh pair.
//
// Concurrent refreshes with the same token (e.g. two browser tabs whose
// access tokens expired together) race on the conditional revoke: exactly
// one wins. The losers fall back to the reuse grace path — if the presented
// token was rotation-revoked within ReuseGrace, they receive a sibling pair
// and the winner's successor stays valid. Hard revocations (logout,
// password change) and tokens reused after the grace window are rejected.
func (s *Service) RotateTokenPair(ctx context.Context, oldRawToken string, user *users.User) (string, string, error) {
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return "", "", err
	}

	oldHash := sha256Hex(oldRawToken)
	current, err := s.refreshRepo.FindByHash(ctx, oldHash)
	if err != nil {
		return "", "", err
	}
	if current == nil {
		return "", "", ErrInvalidToken
	}
	if time.Now().After(current.ExpiresAt) {
		return "", "", ErrExpiredToken
	}

	familyID := current.FamilyID
	if familyID == "" {
		// Tokens minted before family tracking have no family; adopt one
		// so every successor is grouped from here on.
		familyID = uuid.New().String()
	}

	raw := make([]byte, refreshTokenBytes)
	if _, randErr := rand.Read(raw); randErr != nil {
		return "", "", fmt.Errorf("failed to generate random bytes: %w", randErr)
	}
	newRawToken := hex.EncodeToString(raw)
	newHash := sha256Hex(newRawToken)

	rotatedAt := time.Now()
	won, err := s.refreshRepo.RevokeForRotation(ctx, oldHash, newHash, rotatedAt)
	if err != nil {
		return "", "", err
	}

	if !won {
		// A concurrent rotation (or a hard revocation) beat us to this
		// token. Re-read it: only a rotation revocation inside the grace
		// window may mint a sibling successor.
		current, err = s.refreshRepo.FindByHash(ctx, oldHash)
		if err != nil {
			return "", "", err
		}
		if !current.withinReuseGrace(time.Now(), s.config.ReuseGrace) {
			return "", "", ErrRefreshTokenRevoked
		}
	}

	createErr := s.refreshRepo.Create(ctx, user.ID, newHash, familyID, rotatedAt.Add(s.config.RefreshTTL))
	if createErr != nil {
		return "", "", fmt.Errorf("failed to store refresh token: %w", createErr)
	}

	return accessToken, newRawToken, nil
}

func sha256Hex(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

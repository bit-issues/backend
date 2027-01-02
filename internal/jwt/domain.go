package jwt

import (
	"time"

	"github.com/bit-issues/backend/internal/users"
	"github.com/golang-jwt/jwt/v5"
)

// Claims represents the JWT token claims.
type Claims struct {
	jwt.RegisteredClaims

	UserID int64        `json:"user_id"`
	Role   users.Role   `json:"role"`
	Status users.Status `json:"status"`
}

type Token struct {
	UserID    int64
	Value     string
	ExpiresAt time.Time
	Revoked   bool
	// FamilyID links every refresh token minted by one login session and
	// its rotations. NULL for tokens minted before family tracking landed.
	FamilyID string
	// RevokedAt is set when rotation revokes this token in favor of
	// ReplacedByHash. It stays nil while the token is live and on logout /
	// password-change revocations, which are hard revocations without a
	// successor. Rotation-revoked tokens may be reused within a short
	// grace window (see Service); hard-revoked tokens never are.
	RevokedAt      *time.Time
	ReplacedByHash string
}

// withinReuseGrace reports whether this token may still be exchanged after
// rotation. Only rotation revocations carry a successor hash and a revoke
// timestamp; reuse mints a sibling token in the same family that never
// revokes the successor, so concurrent tabs cannot invalidate each other.
func (t *Token) withinReuseGrace(now time.Time, grace time.Duration) bool {
	if t == nil || grace <= 0 {
		return false
	}
	if !t.Revoked || t.ReplacedByHash == "" || t.RevokedAt == nil {
		return false
	}
	return !now.After(t.RevokedAt.Add(grace))
}

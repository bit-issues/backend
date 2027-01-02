package jwt

import (
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/schema"
)

type refreshTokenModel struct {
	bun.BaseModel `bun:"table:refresh_tokens"`

	ID        int64     `bun:"id,pk,autoincrement"`
	UserID    int64     `bun:"user_id"`
	TokenHash string    `bun:"token_hash"`
	ExpiresAt time.Time `bun:"expires_at"`
	Revoked   bool      `bun:"revoked"`
	CreatedAt time.Time `bun:"created_at"`

	// FamilyID groups a login session and its rotations. Nullable: tokens
	// minted before family tracking carry NULL and adopt a family on
	// their first rotation.
	FamilyID       *string    `bun:"family_id,nullzero"`
	ReplacedByHash *string    `bun:"replaced_by_hash,nullzero"`
	RevokedAt      *time.Time `bun:"revoked_at,nullzero"`
}

func newRefreshTokenModel(userID int64, tokenHash string, familyID *string, expiresAt time.Time) *refreshTokenModel {
	return &refreshTokenModel{
		BaseModel: schema.BaseModel{},

		ID:             0,
		UserID:         userID,
		TokenHash:      tokenHash,
		ExpiresAt:      expiresAt,
		Revoked:        false,
		CreatedAt:      time.Now(),
		FamilyID:       familyID,
		ReplacedByHash: nil,
		RevokedAt:      nil,
	}
}

func (m *refreshTokenModel) toDomain() *Token {
	if m == nil {
		return nil
	}
	token := &Token{
		UserID:         m.UserID,
		Value:          m.TokenHash,
		ExpiresAt:      m.ExpiresAt,
		Revoked:        m.Revoked,
		FamilyID:       "",
		RevokedAt:      m.RevokedAt,
		ReplacedByHash: "",
	}
	if m.FamilyID != nil {
		token.FamilyID = *m.FamilyID
	}
	if m.ReplacedByHash != nil {
		token.ReplacedByHash = *m.ReplacedByHash
	}
	return token
}

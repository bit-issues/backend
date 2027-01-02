package jwt

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type Repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(
	ctx context.Context,
	userID int64,
	tokenHash string,
	familyID string,
	expiresAt time.Time,
) error {
	var family *string
	if familyID != "" {
		family = &familyID
	}
	model := newRefreshTokenModel(userID, tokenHash, family, expiresAt)
	if _, err := r.db.NewInsert().Model(model).Exec(ctx); err != nil {
		return fmt.Errorf("failed to create refresh token: %w", err)
	}
	return nil
}

func (r *Repository) FindByHash(ctx context.Context, tokenHash string) (*Token, error) {
	model := new(refreshTokenModel)
	if err := r.db.NewSelect().Model(model).
		Where("token_hash = ?", tokenHash).
		Limit(1).
		Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil //nolint:nilnil // special case
		}
		return nil, fmt.Errorf("failed to find refresh token: %w", err)
	}
	return model.toDomain(), nil
}

func (r *Repository) RevokeByHash(ctx context.Context, tokenHash string) error {
	result, err := r.db.NewUpdate().
		Model((*refreshTokenModel)(nil)).
		Set("revoked = ?", true).
		Where("token_hash = ?", tokenHash).
		Where("revoked = ?", false).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return ErrRefreshTokenRevoked
	}
	return nil
}

// RevokeForRotation atomically revokes the presented token in favor of its
// successor. The revoked = false predicate makes exactly one of several
// concurrent rotations win; the losers fall back to the reuse grace path in
// the service. revoked_at and replaced_by_hash mark the revocation as a
// rotation (eligible for grace), unlike logout/password revocations.
func (r *Repository) RevokeForRotation(
	ctx context.Context,
	tokenHash, replacedByHash string,
	rotatedAt time.Time,
) (bool, error) {
	result, err := r.db.NewUpdate().
		Model((*refreshTokenModel)(nil)).
		Set("revoked = ?", true).
		Set("replaced_by_hash = ?", replacedByHash).
		Set("revoked_at = ?", rotatedAt).
		Where("token_hash = ?", tokenHash).
		Where("revoked = ?", false).
		Where("expires_at > ?", rotatedAt).
		Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to revoke refresh token for rotation: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to get affected rows: %w", err)
	}
	return rows > 0, nil
}

func (r *Repository) RevokeAllForUser(ctx context.Context, userID int64) error {
	if _, err := r.db.NewUpdate().
		Model((*refreshTokenModel)(nil)).
		Set("revoked = ?", true).
		Where("user_id = ?", userID).
		Exec(ctx); err != nil {
		return fmt.Errorf("failed to revoke all refresh tokens for user: %w", err)
	}
	return nil
}

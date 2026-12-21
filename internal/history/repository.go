package history

import (
	"context"
	"fmt"

	"github.com/bit-issues/backend/internal/db"
	"github.com/uptrace/bun"
)

// Repository handles data access operations for history entries.
type Repository struct {
	db *bun.DB
}

// NewRepository creates a new Repository instance with the given database connection.
func NewRepository(db *bun.DB) *Repository {
	return &Repository{db: db}
}

// Record appends an entry on the repository's own connection.
func (r *Repository) Record(ctx context.Context, entry Entry) error {
	model := newHistoryModel(
		entry.SubjectType,
		entry.SubjectID,
		entry.ActorID,
		entry.Action,
		entry.Payload,
		entry.CreatedAt,
	)
	if _, err := r.db.NewInsert().Model(model).Exec(ctx); err != nil {
		return fmt.Errorf("failed to insert history entry: %w", err)
	}

	return nil
}

// List retrieves history entries for a subject newest-first.
func (r *Repository) List(
	ctx context.Context,
	subjectType string,
	subjectID int64,
	limit, offset int,
) ([]Entry, int, error) {
	if limit <= 0 {
		limit = DefaultLimit
	}
	if offset < 0 {
		offset = 0
	}

	models := make([]historyModel, 0)
	query := r.db.NewSelect().
		Model(&models).
		Where("subject_type = ?", subjectType).
		Where("subject_id = ?", subjectID).
		OrderExpr("created_at DESC").
		OrderExpr("id DESC").
		Limit(int64(limit)).
		Offset(int64(offset))

	total, err := query.ScanAndCount(ctx, &models)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list history entries: %w", err)
	}
	count, err := db.CountToInt(total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list history entries: %w", err)
	}

	entries := make([]Entry, 0, len(models))
	for i := range models {
		entries = append(entries, *models[i].toDomain())
	}

	return entries, count, nil
}

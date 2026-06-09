package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/s-iijima0113/mimamori/internal/model"
)

var ErrFamilyNotFound = errors.New("family not found")

type FamilyRepository struct {
	db *sql.DB
}

func NewFamilyRepository(db *sql.DB) *FamilyRepository {
	return &FamilyRepository{db: db}
}

func (r *FamilyRepository) FindByLineGroupID(ctx context.Context, groupID string) (*model.Family, error) {
	f := &model.Family{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, line_group_id, monthly_summary_sent_at, created_at
		FROM families
		WHERE line_group_id = $1
	`, groupID).Scan(&f.ID, &f.LineGroupID, &f.MonthlySummarySentAt, &f.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrFamilyNotFound
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

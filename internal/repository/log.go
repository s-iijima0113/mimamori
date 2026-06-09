package repository

import (
	"context"
	"database/sql"
	"time"
)

type LogRepository struct {
	db *sql.DB
}

func NewLogRepository(db *sql.DB) *LogRepository {
	return &LogRepository{db: db}
}

func (r *LogRepository) Insert(ctx context.Context, memberID, event string, timestamp time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO logs (member_id, event, timestamp)
		VALUES ($1, $2, $3)
	`, memberID, event, timestamp)
	return err
}

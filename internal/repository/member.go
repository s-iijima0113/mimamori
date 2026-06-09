package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/s-iijima0113/mimamori/internal/model"
)

var ErrMemberNotFound = errors.New("member not found")

type MemberRepository struct {
	db *sql.DB
}

func NewMemberRepository(db *sql.DB) *MemberRepository {
	return &MemberRepository{db: db}
}

func (r *MemberRepository) FindByTaskerToken(ctx context.Context, token string) (*model.Member, error) {
	m := &model.Member{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, family_id, name, last_active_at, last_trigger,
		       alert1_sent_at, alert2_sent_at, alert_hours, tasker_token, created_at
		FROM members
		WHERE tasker_token = $1
	`, token).Scan(
		&m.ID, &m.FamilyID, &m.Name, &m.LastActiveAt, &m.LastTrigger,
		&m.Alert1SentAt, &m.Alert2SentAt, &m.AlertHours, &m.TaskerToken, &m.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMemberNotFound
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *MemberRepository) UpdateActivity(ctx context.Context, id string, lastActiveAt time.Time, trigger string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE members
		SET last_active_at = $1,
		    last_trigger   = $2,
		    alert1_sent_at = NULL,
		    alert2_sent_at = NULL
		WHERE id = $3
	`, lastActiveAt, trigger, id)
	return err
}

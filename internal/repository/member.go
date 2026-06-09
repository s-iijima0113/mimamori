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

func (r *MemberRepository) FindAlertActiveByFamilyID(ctx context.Context, familyID string) ([]*model.Member, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, family_id, name, last_active_at, last_trigger,
		       alert1_sent_at, alert2_sent_at, alert_hours, tasker_token, created_at
		FROM members
		WHERE family_id = $1
		AND (alert1_sent_at IS NOT NULL OR alert2_sent_at IS NOT NULL)
	`, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []*model.Member
	for rows.Next() {
		m := &model.Member{}
		if err := rows.Scan(
			&m.ID, &m.FamilyID, &m.Name, &m.LastActiveAt, &m.LastTrigger,
			&m.Alert1SentAt, &m.Alert2SentAt, &m.AlertHours, &m.TaskerToken, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *MemberRepository) FindNeedingAlert1(ctx context.Context) ([]*model.AlertCandidate, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id, m.family_id, m.name, m.last_active_at, m.last_trigger,
		       m.alert1_sent_at, m.alert2_sent_at, m.alert_hours, m.tasker_token, m.created_at,
		       f.line_group_id
		FROM members m
		JOIN families f ON f.id = m.family_id
		WHERE m.last_active_at IS NOT NULL
		AND m.last_active_at < NOW() - (m.alert_hours * INTERVAL '1 hour')
		AND m.alert1_sent_at IS NULL
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAlertCandidates(rows)
}

func (r *MemberRepository) FindNeedingAlert2(ctx context.Context) ([]*model.AlertCandidate, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id, m.family_id, m.name, m.last_active_at, m.last_trigger,
		       m.alert1_sent_at, m.alert2_sent_at, m.alert_hours, m.tasker_token, m.created_at,
		       f.line_group_id
		FROM members m
		JOIN families f ON f.id = m.family_id
		WHERE m.last_active_at IS NOT NULL
		AND m.last_active_at < NOW() - ((m.alert_hours + 12) * INTERVAL '1 hour')
		AND m.alert1_sent_at IS NOT NULL
		AND m.alert2_sent_at IS NULL
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAlertCandidates(rows)
}

func scanAlertCandidates(rows *sql.Rows) ([]*model.AlertCandidate, error) {
	var candidates []*model.AlertCandidate
	for rows.Next() {
		c := &model.AlertCandidate{}
		if err := rows.Scan(
			&c.ID, &c.FamilyID, &c.Name, &c.LastActiveAt, &c.LastTrigger,
			&c.Alert1SentAt, &c.Alert2SentAt, &c.AlertHours, &c.TaskerToken, &c.CreatedAt,
			&c.LineGroupID,
		); err != nil {
			return nil, err
		}
		candidates = append(candidates, c)
	}
	return candidates, rows.Err()
}

func (r *MemberRepository) UpdateAlert1SentAt(ctx context.Context, id string, sentAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE members SET alert1_sent_at = $1 WHERE id = $2`, sentAt, id)
	return err
}

func (r *MemberRepository) UpdateAlert2SentAt(ctx context.Context, id string, sentAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE members SET alert2_sent_at = $1 WHERE id = $2`, sentAt, id)
	return err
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

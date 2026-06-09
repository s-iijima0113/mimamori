package service

import (
	"context"
	"time"

	"github.com/s-iijima0113/mimamori/internal/model"
	"github.com/s-iijima0113/mimamori/internal/repository"
)

type ActivityService struct {
	memberRepo *repository.MemberRepository
	logRepo    *repository.LogRepository
}

func NewActivityService(memberRepo *repository.MemberRepository, logRepo *repository.LogRepository) *ActivityService {
	return &ActivityService{
		memberRepo: memberRepo,
		logRepo:    logRepo,
	}
}

// RecordActivity updates last_active_at, resets alerts, inserts a log.
// Returns the member and whether alerts were active (caller uses for LINE resolve notification).
func (s *ActivityService) RecordActivity(ctx context.Context, token, event string, timestamp time.Time) (alertsWereActive bool, m *model.Member, err error) {
	m, err = s.memberRepo.FindByTaskerToken(ctx, token)
	if err != nil {
		return false, nil, err
	}

	alertsWereActive = m.Alert1SentAt != nil || m.Alert2SentAt != nil

	if err = s.memberRepo.UpdateActivity(ctx, m.ID, timestamp, model.TriggerScreenOn); err != nil {
		return false, nil, err
	}

	if err = s.logRepo.Insert(ctx, m.ID, event, timestamp); err != nil {
		return false, nil, err
	}

	return alertsWereActive, m, nil
}

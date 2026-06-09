package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/s-iijima0113/mimamori/internal/line"
	"github.com/s-iijima0113/mimamori/internal/repository"
)

type AlertService struct {
	memberRepo *repository.MemberRepository
	line       *line.Client
}

func NewAlertService(memberRepo *repository.MemberRepository, lineClient *line.Client) *AlertService {
	return &AlertService{memberRepo: memberRepo, line: lineClient}
}

func (s *AlertService) CheckAndSendAlerts(ctx context.Context) error {
	// alert2を先にチェック（同一ループでalert1更新との競合を防ぐ）
	if err := s.sendAlert2(ctx); err != nil {
		log.Printf("alert2 check error: %v", err)
	}
	if err := s.sendAlert1(ctx); err != nil {
		log.Printf("alert1 check error: %v", err)
	}
	return nil
}

func (s *AlertService) sendAlert1(ctx context.Context) error {
	candidates, err := s.memberRepo.FindNeedingAlert1(ctx)
	if err != nil {
		return err
	}
	for _, c := range candidates {
		// TODO: generate with Claude API
		msg := fmt.Sprintf("%sさん、最近スマホを使っていますか？ご家族が心配しています。", c.Name)
		if err := s.line.SendTextMessage(ctx, c.LineGroupID, msg); err != nil {
			log.Printf("alert1: LINE send error for member %s: %v", c.ID, err)
			continue
		}
		if err := s.memberRepo.UpdateAlert1SentAt(ctx, c.ID, time.Now()); err != nil {
			log.Printf("alert1: update error for member %s: %v", c.ID, err)
		}
	}
	return nil
}

func (s *AlertService) sendAlert2(ctx context.Context) error {
	candidates, err := s.memberRepo.FindNeedingAlert2(ctx)
	if err != nil {
		return err
	}
	for _, c := range candidates {
		// TODO: generate with Claude API
		msg := fmt.Sprintf("%sさんからしばらく連絡がないようです。電話してみませんか？", c.Name)
		if err := s.line.SendTextMessage(ctx, c.LineGroupID, msg); err != nil {
			log.Printf("alert2: LINE send error for member %s: %v", c.ID, err)
			continue
		}
		if err := s.memberRepo.UpdateAlert2SentAt(ctx, c.ID, time.Now()); err != nil {
			log.Printf("alert2: update error for member %s: %v", c.ID, err)
		}
	}
	return nil
}

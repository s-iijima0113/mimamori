package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/s-iijima0113/mimamori/internal/line"
	"github.com/s-iijima0113/mimamori/internal/model"
	"github.com/s-iijima0113/mimamori/internal/repository"
)

type ResolveService struct {
	familyRepo *repository.FamilyRepository
	memberRepo *repository.MemberRepository
	line       *line.Client
}

func NewResolveService(
	familyRepo *repository.FamilyRepository,
	memberRepo *repository.MemberRepository,
	lineClient *line.Client,
) *ResolveService {
	return &ResolveService{
		familyRepo: familyRepo,
		memberRepo: memberRepo,
		line:       lineClient,
	}
}

// ResolveByLineGroup resolves active alerts for all members in the group.
// Called when any message is received in the LINE group.
func (s *ResolveService) ResolveByLineGroup(ctx context.Context, groupID string) error {
	family, err := s.familyRepo.FindByLineGroupID(ctx, groupID)
	if err != nil {
		return err
	}

	members, err := s.memberRepo.FindAlertActiveByFamilyID(ctx, family.ID)
	if err != nil {
		return err
	}

	for _, m := range members {
		if err := s.memberRepo.UpdateActivity(ctx, m.ID, time.Now(), model.TriggerLineReply); err != nil {
			log.Printf("resolve: failed to update member %s: %v", m.ID, err)
			continue
		}

		// TODO: generate with Claude API
		msg := fmt.Sprintf("%sさんがLINEを返信しました。ご安心ください。", m.Name)
		if err := s.line.SendTextMessage(ctx, groupID, msg); err != nil {
			log.Printf("resolve: failed to send LINE message for member %s: %v", m.ID, err)
		}
	}

	return nil
}

package model

import "time"

type Family struct {
	ID                   string
	LineGroupID          string
	MonthlySummarySentAt *time.Time
	CreatedAt            time.Time
}

type Member struct {
	ID            string
	FamilyID      string
	Name          string
	LastActiveAt  *time.Time
	LastTrigger   *string
	Alert1SentAt  *time.Time
	Alert2SentAt  *time.Time
	AlertHours    int
	TaskerToken   string
	CreatedAt     time.Time
}

type Log struct {
	ID        int64
	MemberID  string
	Event     string
	Timestamp time.Time
	CreatedAt time.Time
}

type AlertCandidate struct {
	Member
	LineGroupID string
}

const (
	EventScreenOn  = "screen_on"
	EventScreenOff = "screen_off"

	TriggerLineReply = "line_reply"
	TriggerScreenOn  = "screen_on"
)

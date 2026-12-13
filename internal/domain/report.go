package domain

import "time"

var ReportReasons = map[string]bool{
	"spam":            true,
	"harassment":      true,
	"illegal_content": true,
	"scam":            true,
	"other":           true,
}

func IsValidReportReason(reason string) bool {
	return ReportReasons[reason]
}

type Report struct {
	ID             int       `db:"id" json:"id"`
	ReporterID     int       `db:"reporter_id" json:"reporter_id"`
	ReportedUserID int       `db:"reported_user_id" json:"reported_user_id"`
	ChatID         *int      `db:"chat_id" json:"chat_id,omitempty"`
	MessageID      *int      `db:"message_id" json:"message_id,omitempty"`
	Reason         string    `db:"reason" json:"reason"`
	Details        *string   `db:"details" json:"details,omitempty"`
	Status         string    `db:"status" json:"status"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}

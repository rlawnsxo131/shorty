package entity

import (
	"database/sql"
	"time"
)

type AccountHistory struct {
	AccountHistoryID uint64         `db:"account_history_id"`
	AccountID        uint64         `db:"account_id"`
	EventType        string         `db:"event_type"`
	Description      sql.NullString `db:"description"`
	IPAddress        sql.NullString `db:"ip_address"`
	UserAgent        sql.NullString `db:"user_agent"`
	CreatedAt        time.Time      `db:"created_at"`
}

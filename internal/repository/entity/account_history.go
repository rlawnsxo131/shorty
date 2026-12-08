package entity

import "time"

type AccountHistory struct {
	AccountHistoryID uint64
	AccountID        uint64
	AccountUUID      string
	Role             Role
	CreatedAt        time.Time
}

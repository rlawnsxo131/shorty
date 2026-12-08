package entity

import "time"

type LinkHistory struct {
	LinkHistoryID uint64
	LinkID        uint64
	LinkUUID      string
	OriginURL     string
	ShortURL      string
	CreatedAt     time.Time
}

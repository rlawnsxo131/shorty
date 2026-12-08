package entity

import "time"

type Link struct {
	LinkID    uint64
	LinkUUID  string
	OriginURL string
	ShortURL  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

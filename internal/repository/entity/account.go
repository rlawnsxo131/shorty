package entity

import "time"

type Role string

const (
	RoleAdmin Role = "MASTER"
	RoleUser  Role = "MEMBER"
	RoleGuest Role = "GUEST"
)

type Account struct {
	AccountID   int64
	AccountUUID string
	Role        Role
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

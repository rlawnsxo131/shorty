package entity

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type AccountRole string

const (
	AccountRoleMaster AccountRole = "MASTER"
	AccountRoleMember AccountRole = "MEMBER"
	AccountRoleGuest  AccountRole = "GUEST"
)

type AccountStatus string

const (
	AccountStatusActive    AccountStatus = "ACTIVE"
	AccountStatusInactive  AccountStatus = "INACTIVE"
	AccountStatusSuspended AccountStatus = "SUSPENDED"
)

type AuthProvider string

const (
	AuthProviderLocal    AuthProvider = "LOCAL"
	AuthProviderInternal AuthProvider = "INTERNAL"
)

type Account struct {
	AccountID   uint64        `db:"account_id"`
	AccountUUID uuid.UUID     `db:"account_uuid"`
	Role        AccountRole   `db:"role"`
	Status      AccountStatus `db:"status"`
	CreatedAt   time.Time     `db:"created_at"`
	UpdatedAt   time.Time     `db:"updated_at"`
	DeletedAt   sql.NullTime  `db:"deleted_at"`
}

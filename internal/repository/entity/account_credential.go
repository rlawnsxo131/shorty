package entity

import (
	"database/sql"
	"time"
)

type AccountCredential struct {
	AccountCredentialID uint64         `db:"account_credential_id"`
	AccountID           uint64         `db:"account_id"`
	Provider            AuthProvider   `db:"provider"`
	Identifier          string         `db:"identifier"`
	PasswordHash        sql.NullString `db:"password_hash"`
	CreatedAt           time.Time      `db:"created_at"`
	UpdatedAt           time.Time      `db:"updated_at"`
	DeletedAt           sql.NullTime   `db:"deleted_at"`
}

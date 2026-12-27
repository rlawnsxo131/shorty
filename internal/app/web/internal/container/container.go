package container

import (
	"database/sql"
)

type Container struct{}

func New(db *sql.DB) *Container {
	return &Container{}
}

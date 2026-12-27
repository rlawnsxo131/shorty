package container

import (
	"database/sql"
	"sync"
)

type Container struct{}

var (
	_onceContainer sync.Once
	container      *Container
)

func New(db *sql.DB) *Container {
	_onceContainer.Do(func() {
		container = &Container{}
	})
	return container
}

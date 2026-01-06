package model

import (
	"time"

	"github.com/google/uuid"
)

type Todo struct {
	CreatedAt    time.Time
	Description  *string
	Id           uuid.UUID
	IsDone       bool
	LastEditedAt time.Time
	Title        string
}

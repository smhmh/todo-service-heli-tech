package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Todo struct {
	ID          uuid.UUID
	Description string
	DueDate     time.Time
}

func (t *Todo) Validate() error {
	if t.Description == "" {
		return errors.New("description required")
	}
	if t.DueDate.IsZero() {
		return errors.New("due date required")
	}
	if t.DueDate.Before(time.Now()) {
		return errors.New("due date must be in the future")
	}
	return nil
}

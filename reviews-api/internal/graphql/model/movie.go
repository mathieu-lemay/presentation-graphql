package model

import (
	"github.com/google/uuid"
)

type Movie struct {
	ID uuid.UUID
}

func (Movie) IsEntity() {}

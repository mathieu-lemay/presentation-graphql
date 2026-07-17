package service

import (
	"time"

	"github.com/google/uuid"
)

type Review struct {
	ID        uuid.UUID
	MovieID   uuid.UUID `yaml:"movie_id"`
	Author    string
	Rating    uint
	Review    string
	Timestamp time.Time
}

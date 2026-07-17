package model

import (
	"time"

	"github.com/google/uuid"
)

type Movie struct {
	ID          uuid.UUID   `json:"id"`
	Title       string      `json:"title"`
	Synopsis    *string     `json:"synopsis,omitempty"`
	ReleaseDate time.Time   `json:"releaseDate"`
	Director    string      `json:"director"`
	Rating      MovieRating `json:"rating"`
}

func (Movie) IsEntity() {}

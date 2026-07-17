//go:generate go tool go-enum --names --values --marshal --output-suffix=_enum.gen
package service

import (
	"time"

	"github.com/google/uuid"
)

type Movie struct {
	ID          uuid.UUID
	Title       string
	Synopsis    *string
	ReleaseDate time.Time `yaml:"release_date"`
	Director    string
	Rating      MovieRating
}

// MovieRating is an enum representing the age rating of a movie
// ENUM(Unrated, G, PG, PG13, R, NC17)
type MovieRating string

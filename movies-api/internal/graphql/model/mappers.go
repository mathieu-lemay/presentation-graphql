package model

import (
	"fmt"

	"github.com/mathieu-lemay/presentation-graphql/movies-api/internal/service"
)

func MapMovie(m *service.Movie) (*Movie, error) {
	rating, err := mapRating(m.Rating)
	if err != nil {
		return nil, err
	}

	return &Movie{
		ID:          m.ID,
		Title:       m.Title,
		Synopsis:    m.Synopsis,
		ReleaseDate: m.ReleaseDate,
		Director:    m.Director,
		Rating:      rating,
	}, nil
}

func mapRating(r service.MovieRating) (MovieRating, error) {
	switch r {
	case service.MovieRatingUnrated:
		return MovieRatingUnrated, nil
	case service.MovieRatingG:
		return MovieRatingG, nil
	case service.MovieRatingPG:
		return MovieRatingPg, nil
	case service.MovieRatingPG13:
		return MovieRatingPg13, nil
	case service.MovieRatingR:
		return MovieRatingR, nil
	case service.MovieRatingNC17:
		return MovieRatingNc17, nil
	default:
		return "", fmt.Errorf("unknown rating: %v", r)
	}
}

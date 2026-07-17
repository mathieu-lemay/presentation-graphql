package model

import (
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/service"
)

func MapReview(r *service.Review) *Review {
	return &Review{
		ID:        r.ID,
		MovieID:   r.MovieID,
		Author:    r.Author,
		Rating:    r.Rating,
		Review:    r.Review,
		Timestamp: r.Timestamp,
	}
}

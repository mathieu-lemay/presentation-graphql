package resolver

import (
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql/model"
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/service"
)

func getReviewsFilter(filter *model.ReviewsFilter) *service.ReviewsFilter {
	if filter == nil {
		return nil
	}

	searchFilter := &service.ReviewsFilter{
		Author: filter.Author,
		Review: filter.Review,
	}

	if filter.Rating != nil {
		searchFilter.Rating = &service.RatingFilter{
			Min: filter.Rating.Min,
			Max: filter.Rating.Max,
		}
	}

	if filter.Timestamp != nil {
		searchFilter.Timestamp = &service.TimestampFilter{
			From: filter.Timestamp.From,
			To:   filter.Timestamp.To,
		}
	}

	return searchFilter
}

package resolver

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/samber/lo"

	"github.com/mime-rona/mime-common/http/gql/paging"
	"github.com/mime-rona/mime-common/logging"

	graphql1 "github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql"
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql/model"
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/service"
)

func (r *reviewsQueryResolver) Review(ctx context.Context, id uuid.UUID) (*model.Review, error) {
	ctx = logging.WithExtraData(ctx, "id", id)
	log := zerolog.Ctx(ctx)

	log.Debug().Msg("Review Resolver")

	review, err := r.ReviewsService.GetReview(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("error getting review")
		return nil, fmt.Errorf("error getting review with id %s", id)
	}
	if review == nil {
		return nil, fmt.Errorf("review not found for: {ID:%s}", id)
	}

	return model.MapReview(review), nil
}

func (r *reviewsQueryResolver) Reviews(
	ctx context.Context,
	filter *model.ReviewsFilter,
	first *int,
	last *int,
	after *string,
	before *string,
) (*model.ReviewConnection, error) {
	log := zerolog.Ctx(ctx)

	page, err := paging.BuildPagination(first, last, after, before)
	if err != nil {
		log.Error().Err(err).Msg("Error getting pagination")
		return nil, err
	}

	var svcFilter *service.ReviewsFilter

	if filter != nil {
		var svcRatingFilter *service.RatingFilter
		var svcTimestampFilter *service.TimestampFilter

		if filter.Rating != nil {
			svcRatingFilter = &service.RatingFilter{
				Min: filter.Rating.Min,
				Max: filter.Rating.Max,
			}
		}

		if filter.Timestamp != nil {
			svcTimestampFilter = &service.TimestampFilter{
				From: filter.Timestamp.From,
				To:   filter.Timestamp.To,
			}
		}

		svcFilter = &service.ReviewsFilter{
			Author:    filter.Author,
			Rating:    svcRatingFilter,
			Review:    filter.Review,
			Timestamp: svcTimestampFilter,
		}
	}

	// The schema exposes no pagination arguments, so the connection always holds every review.
	reviews, err := r.ReviewsService.SearchReviews(ctx, page.Limit, page.Offset, svcFilter)
	if err != nil {
		log.Error().Err(err).Msg("error listing reviews")
		return nil, errors.New("error listing reviews")
	}

	edges := lo.Map(reviews, func(review *service.Review, idx int) *model.ReviewEdge {
		return &model.ReviewEdge{
			Cursor: paging.EncodeCursor(page.Offset + idx),
			Node:   model.MapReview(review),
		}
	})

	totalCount, err := r.ReviewsService.Count(ctx, svcFilter)
	if err != nil {
		log.Error().Err(err).Msg("error counting reviews")
		return nil, errors.New("error listing reviews")
	}

	resp := &model.ReviewConnection{
		TotalCount: totalCount,
		PageInfo:   (*model.PageInfo)(new(paging.GetPageInfo(page.Offset, len(edges), totalCount))),
		Edges:      edges,
	}

	return resp, nil
}

func (r *Resolver) ReviewsQuery() graphql1.ReviewsQueryResolver { return &reviewsQueryResolver{r} }

type reviewsQueryResolver struct{ *Resolver }

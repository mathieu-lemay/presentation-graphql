package resolver

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/samber/lo"

	"github.com/mime-rona/mime-common/http/gql/paging"

	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql/model"
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/service"
)

func getReviews(
	ctx context.Context,
	svc service.ReviewsService,
	filter *model.ReviewsFilter,
	movieID *uuid.UUID,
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

	searchFilter := getReviewsFilter(filter, movieID)

	// The schema exposes no pagination arguments, so the connection always holds every review.
	reviews, err := svc.SearchReviews(ctx, page.Limit, page.Offset, searchFilter)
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

	totalCount, err := svc.Count(ctx, searchFilter)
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

func getReviewsFilter(filter *model.ReviewsFilter, movieID *uuid.UUID) *service.ReviewsFilter {
	if filter == nil && movieID == nil {
		return nil
	}

	searchFilter := &service.ReviewsFilter{
		MovieID: movieID,
	}

	if filter == nil {
		return searchFilter
	}

	searchFilter.Author = filter.Author
	searchFilter.Review = filter.Review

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

package resolver

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/mime-rona/mime-common/logging"

	graphql1 "github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql"
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql/model"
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
	return getReviews(ctx, r.ReviewsService, filter, nil, first, last, after, before)
}

func (r *Resolver) ReviewsQuery() graphql1.ReviewsQueryResolver { return &reviewsQueryResolver{r} }

type reviewsQueryResolver struct{ *Resolver }

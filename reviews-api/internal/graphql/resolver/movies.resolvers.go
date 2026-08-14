package resolver

import (
	"context"

	graphql1 "github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql"
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql/model"
)

func (r *movieResolver) Reviews(
	ctx context.Context,
	obj *model.Movie,
	filter *model.ReviewsFilter,
	first *int,
	last *int,
	after *string,
	before *string,
) (*model.ReviewConnection, error) {
	return getReviews(ctx, r.ReviewsService, filter, &obj.ID, first, last, after, before)
}

func (r *Resolver) Movie() graphql1.MovieResolver { return &movieResolver{r} }

type movieResolver struct{ *Resolver }

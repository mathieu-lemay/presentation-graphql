package resolver

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	graphql1 "github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql"
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql/model"
)

// FindMovieByID is required for gqlgen to resolve the internal id-only wrapper struct.
// This boilerplate might be removed in a future version of gqlgen that can no-op id only nodes.
func (r *entityResolver) FindMovieByID(ctx context.Context, id uuid.UUID) (*model.Movie, error) {
	return &model.Movie{
		ID: id,
	}, nil
}

func (r *entityResolver) FindReviewByMovieID(
	ctx context.Context,
	movieID uuid.UUID,
) (*model.Review, error) {
	panic(fmt.Errorf("not implemented: FindReviewByMovieID - findReviewByMovieID"))
}

func (r *Resolver) Entity() graphql1.EntityResolver { return &entityResolver{r} }

type entityResolver struct{ *Resolver }

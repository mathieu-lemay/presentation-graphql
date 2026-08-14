package resolver

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	graphql1 "github.com/mathieu-lemay/presentation-graphql/movies-api/internal/graphql"
	"github.com/mathieu-lemay/presentation-graphql/movies-api/internal/graphql/model"
)

func (r *entityResolver) FindMovieByID(ctx context.Context, id uuid.UUID) (*model.Movie, error) {
	panic(fmt.Errorf("not implemented: FindMovieByID - findMovieByID"))
}

// FindReviewByMovieID is required for gqlgen to resolve the internal id-only wrapper struct.
// This boilerplate might be removed in a future version of gqlgen that can no-op id only nodes.
func (r *entityResolver) FindReviewByMovieID(
	ctx context.Context,
	movieID uuid.UUID,
) (*model.Review, error) {
	movie, err := r.MoviesQuery().Movie(ctx, movieID)
	if err != nil {
		return nil, err
	}
	return &model.Review{MovieID: movieID, Movie: movie}, nil
}

func (r *Resolver) Entity() graphql1.EntityResolver { return &entityResolver{r} }

type entityResolver struct{ *Resolver }

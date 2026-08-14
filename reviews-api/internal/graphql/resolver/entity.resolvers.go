package resolver

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	graphql1 "github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql"
	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/graphql/model"
)

func (r *entityResolver) FindReviewByMovieID(
	ctx context.Context,
	movieID uuid.UUID,
) (*model.Review, error) {
	panic(fmt.Errorf("not implemented: FindReviewByMovieID - findReviewByMovieID"))
}

func (r *Resolver) Entity() graphql1.EntityResolver { return &entityResolver{r} }

type entityResolver struct{ *Resolver }

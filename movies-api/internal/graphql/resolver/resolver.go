package resolver

import (
	"context"

	"github.com/mime-rona/mime-common/http/gql/subgraph"

	"github.com/mathieu-lemay/presentation-graphql/movies-api/internal/service"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	MoviesService service.MoviesService
}

func loaders(ctx context.Context) *Loaders {
	return subgraph.Loaders[*Loaders](ctx)
}

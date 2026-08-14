package resolver

import (
	"github.com/google/uuid"
	"github.com/vikstrous/dataloadgen"

	"github.com/mime-rona/mime-common/http/gql/subgraph"

	"github.com/mathieu-lemay/presentation-graphql/movies-api/internal/service"
)

type Loaders struct {
	movies *dataloadgen.Loader[uuid.UUID, *service.Movie]
}

func NewLoaders(svc service.MoviesService) *Loaders {
	moviesFetcher := subgraph.NewIDMappedFetcher(
		subgraph.IDFetcherConfig[uuid.UUID, service.Movie]{
			FetchByIDs: svc.GetMovies,
			IDOf: func(entity *service.Movie) uuid.UUID {
				return entity.ID
			},
		},
	)

	return &Loaders{
		movies: dataloadgen.NewMappedLoader(moviesFetcher.Fetch),
	}
}

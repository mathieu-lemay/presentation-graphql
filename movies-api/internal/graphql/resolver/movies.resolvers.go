package resolver

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/samber/lo"

	"github.com/mime-rona/mime-common/http/gql"
	"github.com/mime-rona/mime-common/http/gql/paging"
	"github.com/mime-rona/mime-common/logging"

	graphql1 "github.com/mathieu-lemay/presentation-graphql/movies-api/internal/graphql"
	"github.com/mathieu-lemay/presentation-graphql/movies-api/internal/graphql/model"
	"github.com/mathieu-lemay/presentation-graphql/movies-api/internal/service"
)

func (r *movieResolver) Suggestions(ctx context.Context, obj *model.Movie) ([]uuid.UUID, error) {
	delay := time.Duration(
		rand.Intn(2500), //nolint:gosec // We don't need cryptographically secure randomness
	) * time.Millisecond
	time.Sleep(delay)
	zerolog.Ctx(ctx).Debug().Dur("delay", delay).Msg("oof, that was slow")

	n := rand.Intn(5) //nolint:gosec // We don't need cryptographically secure randomness
	if n == 0 {
		return nil, nil
	}

	resp := make([]uuid.UUID, n)
	for i := range resp {
		resp[i] = uuid.New()
	}

	return resp, nil
}

func (r *moviesMutationResolver) CreateMovie(
	ctx context.Context,
	input model.CreateMovieInput,
) (*model.Movie, error) {
	log := zerolog.Ctx(ctx)

	log.Debug().Interface("input", input).Msg("Creating movie")

	if input.Title == "Plan 9 from Outer Space" {
		return nil, gql.NewUserError(
			"NO GOD! PLEASE NO!!! NOOOOOOOOOO!",
			"user tried to create a shitty movie",
		)
	}

	m := &model.Movie{
		ID:          uuid.New(),
		Title:       input.Title,
		Synopsis:    input.Synopsis,
		ReleaseDate: input.ReleaseDate,
		Director:    input.Director,
		Rating:      input.Rating,
	}

	return m, nil
}

func (r *moviesQueryResolver) Movie(ctx context.Context, id uuid.UUID) (*model.Movie, error) {
	ctx = logging.WithExtraData(ctx, "id", id)
	log := zerolog.Ctx(ctx)

	log.Debug().Msg("Movie Resolver")

	movie, err := loaders(ctx).movies.Load(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("error getting movie")
	}
	if movie == nil {
		return nil, fmt.Errorf("movie not found for: {ID:%s}", id)
	}

	resp, err := model.MapMovie(movie)
	if err != nil {
		log.Error().Err(err).Msg("error mapping movie")
		return nil, errors.New("internal server error")
	}

	return resp, nil
}

func (r *moviesQueryResolver) Movies(
	ctx context.Context,
	filter *model.MoviesFilter,
	first *int,
	last *int,
	after *string,
	before *string,
) (*model.MovieConnection, error) {
	log := zerolog.Ctx(ctx)

	log.Debug().
		Interface("filter", filter).
		Interface("first", first).
		Interface("last", last).
		Interface("after", after).
		Interface("before", before).
		Msg("GraphQL Resolver - Movies")

	page, err := paging.BuildPagination(first, last, after, before)
	if err != nil {
		log.Error().Err(err).Msg("Error getting pagination")
		return nil, err
	}

	var svcFilter *service.MoviesFilter
	if filter != nil {
		svcFilter = &service.MoviesFilter{
			Title:    filter.Title,
			Director: filter.Director,
			Rating:   (*service.MovieRating)(filter.Rating),
		}
	}

	movies, err := r.MoviesService.SearchMovies(ctx, page.Limit, page.Offset, svcFilter)
	if err != nil {
		log.Error().Err(err).Msg("error listing movies")
		return nil, errors.New("error listing movies")
	}

	nodes, err := lo.MapErr(movies, func(m *service.Movie, _ int) (*model.Movie, error) {
		return model.MapMovie(m)
	})
	if err != nil {
		log.Error().Err(err).Msg("error mapping movies")
		return nil, errors.New("internal server error")
	}

	edges := lo.Map(nodes, func(node *model.Movie, idx int) *model.MovieEdge {
		return &model.MovieEdge{
			Cursor: paging.EncodeCursor(page.Offset + idx),
			Node:   node,
		}
	})

	totalCount, err := r.MoviesService.Count(ctx, svcFilter)
	if err != nil {
		log.Error().Err(err).Msg("error counting movies")
		return nil, errors.New("error listing movies")
	}

	resp := &model.MovieConnection{
		TotalCount: totalCount,
		PageInfo:   (*model.PageInfo)(new(paging.GetPageInfo(page.Offset, len(edges), totalCount))),
		Edges:      edges,
	}

	return resp, nil
}

func (r *Resolver) Movie() graphql1.MovieResolver { return &movieResolver{r} }

func (r *Resolver) MoviesMutation() graphql1.MoviesMutationResolver {
	return &moviesMutationResolver{r}
}

func (r *Resolver) MoviesQuery() graphql1.MoviesQueryResolver { return &moviesQueryResolver{r} }

type (
	movieResolver          struct{ *Resolver }
	moviesMutationResolver struct{ *Resolver }
	moviesQueryResolver    struct{ *Resolver }
)

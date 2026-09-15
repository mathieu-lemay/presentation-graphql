package service

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/RogueConsultingDev/grust/it"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/samber/lo"

	"github.com/mime-rona/mime-common/telemetry"
)

type MoviesService interface {
	GetMovie(ctx context.Context, id uuid.UUID) (*Movie, error)
	GetMovies(ctx context.Context, ids []uuid.UUID) ([]*Movie, error)
	SearchMovies(ctx context.Context, limit int, offset int, filter *MoviesFilter) ([]*Movie, error)
	Count(ctx context.Context, filter *MoviesFilter) (int, error)
}

var _ MoviesService = (*MovieServiceImpl)(nil)

type MovieServiceImpl struct{}

func (s *MovieServiceImpl) GetMovie(ctx context.Context, id uuid.UUID) (*Movie, error) {
	_, span := telemetry.StartSpan(ctx, fmt.Sprintf("service/GetMovie %s", id))
	defer span.End()

	zerolog.Ctx(ctx).Debug().Stringer("id", id).Msg("GetMovie")

	movies := Movies()

	movie, ok := lo.Find(movies, func(movie *Movie) bool {
		return movie.ID == id
	})

	if !ok {
		return nil, nil
	}

	return movie, nil
}

func (s *MovieServiceImpl) GetMovies(
	ctx context.Context,
	ids []uuid.UUID,
) ([]*Movie, error) {
	ctx, span := telemetry.StartSpan(ctx, fmt.Sprintf("service/GetMovies %+v", ids))
	defer span.End()

	zerolog.Ctx(ctx).Debug().Stringers("ids", zerolog.AsStringers(ids)).Msg("GetMovies")

	if len(ids) == 0 {
		return nil, nil
	}

	movies := Movies()
	movies = slices.SortedFunc(slices.Values(movies), func(a, b *Movie) int {
		return cmp.Compare(a.Title, b.Title)
	})

	return it.New(movies).Filter(func(movie *Movie) bool {
		return slices.Contains(ids, movie.ID)
	}).Collect()
}

func (s *MovieServiceImpl) SearchMovies(
	ctx context.Context,
	limit int,
	offset int,
	filter *MoviesFilter,
) ([]*Movie, error) {
	ctx, span := telemetry.StartSpan(ctx, fmt.Sprintf("service/SearchMovies %+v", filter))
	defer span.End()

	zerolog.Ctx(ctx).
		Debug().
		Interface("filter", filter).
		Int("offset", offset).
		Int("limit", limit).
		Msg("SearchMovies")

	if limit == 0 {
		return nil, nil
	}

	movies := Movies()
	movies = slices.SortedFunc(slices.Values(movies), func(a, b *Movie) int {
		return cmp.Compare(a.Title, b.Title)
	})

	return it.New(movies).Filter(filter.Predicate()).Skip(offset).Take(limit).Collect()
}

func (s *MovieServiceImpl) Count(_ context.Context, filter *MoviesFilter) (int, error) {
	return it.New(Movies()).Filter(filter.Predicate()).Count()
}

type MoviesFilter struct {
	Title    *string
	Director *string
	Rating   *MovieRating
}

func (f *MoviesFilter) Predicate() func(*Movie) bool {
	if f == nil {
		return func(*Movie) bool {
			return true
		}
	}

	return func(m *Movie) bool {
		if f.Title != nil &&
			!strings.Contains(strings.ToLower(m.Title), strings.ToLower(*f.Title)) {
			return false
		}
		if f.Director != nil &&
			!strings.Contains(strings.ToLower(m.Director), strings.ToLower(*f.Director)) {
			return false
		}
		if f.Rating != nil && *f.Rating != m.Rating {
			return false
		}
		return true
	}
}

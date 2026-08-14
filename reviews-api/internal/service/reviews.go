package service

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/RogueConsultingDev/grust/it"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/samber/lo"

	"github.com/mime-rona/mime-common/telemetry"
)

type ReviewsService interface {
	GetReview(ctx context.Context, id uuid.UUID) (*Review, error)
	SearchReviews(
		ctx context.Context,
		limit int,
		offset int,
		filter *ReviewsFilter,
	) ([]*Review, error)
	Count(ctx context.Context, filter *ReviewsFilter) (int, error)
}

var _ ReviewsService = (*ReviewServiceImpl)(nil)

type ReviewServiceImpl struct{}

func (s *ReviewServiceImpl) GetReview(ctx context.Context, id uuid.UUID) (*Review, error) {
	ctx, span := telemetry.StartSpan(ctx, fmt.Sprintf("service/GetReview %s", id))
	defer span.End()

	zerolog.Ctx(ctx).Debug().Stringer("id", id).Msg("GetReview")

	reviews := Reviews()

	review, ok := lo.Find(reviews, func(review *Review) bool {
		return review.ID == id
	})

	if !ok {
		return nil, nil
	}

	return review, nil
}

func (s *ReviewServiceImpl) SearchReviews(
	ctx context.Context,
	limit int,
	offset int,
	filter *ReviewsFilter,
) ([]*Review, error) {
	ctx, span := telemetry.StartSpan(ctx, fmt.Sprintf("service/SearchReviews %+v", filter))
	defer span.End()

	zerolog.Ctx(ctx).
		Debug().
		Interface("filter", filter).
		Int("offset", offset).
		Int("limit", limit).
		Msg("GetReviews")

	if limit == 0 {
		return nil, nil
	}

	reviews := Reviews()
	reviews = slices.SortedFunc(slices.Values(reviews), func(a, b *Review) int {
		// Most recent first, tie-broken on the id to keep the order stable.
		return cmp.Or(b.Timestamp.Compare(a.Timestamp), cmp.Compare(a.ID.String(), b.ID.String()))
	})

	return it.New(reviews).Filter(filter.Predicate()).Skip(offset).Take(limit).Collect()
}

func (s *ReviewServiceImpl) Count(_ context.Context, filter *ReviewsFilter) (int, error) {
	return it.New(Reviews()).Filter(filter.Predicate()).Count()
}

type ReviewsFilter struct {
	MovieID   *uuid.UUID
	Author    *string
	Rating    *RatingFilter
	Review    *string
	Timestamp *TimestampFilter
}

func (f *ReviewsFilter) Predicate() func(*Review) bool {
	if f == nil {
		return func(*Review) bool {
			return true
		}
	}

	ratingP := f.Rating.Predicate()
	timestampP := f.Timestamp.Predicate()

	return func(r *Review) bool {
		if f.MovieID != nil && *f.MovieID != r.MovieID {
			return false
		}
		if f.Author != nil &&
			!strings.Contains(strings.ToLower(r.Author), strings.ToLower(*f.Author)) {
			return false
		}
		if f.Review != nil &&
			!strings.Contains(strings.ToLower(r.Review), strings.ToLower(*f.Review)) {
			return false
		}
		if !ratingP(r) {
			return false
		}
		if !timestampP(r) {
			return false
		}
		return true
	}
}

type RatingFilter struct {
	Min *uint
	Max *uint
}

func (f *RatingFilter) Predicate() func(*Review) bool {
	if f == nil {
		return func(*Review) bool {
			return true
		}
	}

	return func(r *Review) bool {
		if f.Min != nil && r.Rating < *f.Min {
			return false
		}
		if f.Max != nil && r.Rating > *f.Max {
			return false
		}

		return true
	}
}

type TimestampFilter struct {
	From *time.Time
	To   *time.Time
}

func (f *TimestampFilter) Predicate() func(*Review) bool {
	if f == nil {
		return func(*Review) bool {
			return true
		}
	}

	return func(r *Review) bool {
		if f.From != nil && r.Timestamp.Before(*f.From) {
			return false
		}
		if f.To != nil && r.Timestamp.After(*f.To) {
			return false
		}

		return true
	}
}

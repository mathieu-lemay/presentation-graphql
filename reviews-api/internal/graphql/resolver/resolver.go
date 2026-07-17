package resolver

import "github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/service"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	ReviewsService service.ReviewsService
}

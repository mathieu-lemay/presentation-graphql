package api

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/mime-rona/mime-common/http/gql/subgraph"
	"github.com/mime-rona/mime-common/http/gqlhandler"
	"github.com/mime-rona/mime-common/http/health"
	"github.com/mime-rona/mime-common/http/middlewares"
	"github.com/mime-rona/mime-common/telemetry"

	gql "github.com/mathieu-lemay/presentation-graphql/movies-api/internal/graphql"
	"github.com/mathieu-lemay/presentation-graphql/movies-api/internal/graphql/resolver"
	"github.com/mathieu-lemay/presentation-graphql/movies-api/internal/service"
)

func graphqlHandler(svc service.MoviesService) gin.HandlerFunc {
	resolvers := &resolver.Resolver{
		MoviesService: svc,
	}

	h := gqlhandler.New(
		gql.NewExecutableSchema(gql.Config{Resolvers: resolvers}),
	)

	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func CreateRouter(ctx context.Context) (router *gin.Engine, shutdown func(context.Context)) {
	log := zerolog.Ctx(ctx)

	router = gin.New()
	middlewares.UseBasicMiddlewares(router)

	shutdownOtel, err := telemetry.SetupOpenTelemetry(ctx)
	if err != nil {
		// notest
		log.Fatal().Err(err).Msg("Error initializing open telemetry")
	}

	movieService := &service.MovieServiceImpl{}
	dlFactory := func() *resolver.Loaders {
		return resolver.NewLoaders(movieService)
	}

	router.Use(subgraph.DataloaderInjectorMiddleware(dlFactory))

	gqlHandler := graphqlHandler(movieService)

	router.POST("/graphql", gqlHandler)

	health.RegisterHealthChecks(router)

	return router, func(context.Context) {
		err := shutdownOtel(ctx)
		if err != nil {
			log.Error().Err(err).Msg("Error shutting down open telemetry")
		}
	}
}

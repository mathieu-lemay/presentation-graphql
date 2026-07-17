package main

import (
	"context"
	"fmt"

	"github.com/rs/zerolog"

	"github.com/mime-rona/mime-common/config"
	"github.com/mime-rona/mime-common/http/gql/paging"
	"github.com/mime-rona/mime-common/logging"

	"github.com/mathieu-lemay/presentation-graphql/reviews-api/internal/api"
)

func main() {
	ctx := context.Background()

	config.LoadEnv()
	err := logging.ConfigureLogger(logging.WithHooks(
		logging.OtelSpanHook{},
		logging.ContextDataHook{},
		logging.NewServiceMetadataHook(),
	))
	if err != nil {
		panic(fmt.Errorf("error configuring logger: %w", err))
	}

	log := zerolog.Ctx(ctx)

	var apiConfig api.Config
	err = config.ParseFromEnv(ctx, &apiConfig)
	if err != nil {
		log.Fatal().Err(err).Msg("Error initializing api config")
	}

	// Use plain index cursor for debugging
	paging.SetCursorProvider(paging.PlainIndexCursorProvider{})

	router, routerShutdown := api.CreateRouter(ctx)
	defer routerShutdown(ctx)

	host := apiConfig.GetHost()
	log.Info().Str("host", host).Msg("Starting api")

	err = router.Run(host)
	if err != nil {
		log.Error().Err(err).Msg("Error running api")
	}
}

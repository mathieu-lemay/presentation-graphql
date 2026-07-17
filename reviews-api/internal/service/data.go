package service

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/goccy/go-yaml"
	"github.com/rs/zerolog"
)

var _reviewsOnce sync.Once
var _reviews []*Review

func Reviews() []*Review {
	_reviewsOnce.Do(loadData)

	return _reviews
}

func loadData() {
	dataFilePath := os.Getenv("MIME_DATA_FILE_PATH")
	if dataFilePath == "" {
		_, f, _, _ := runtime.Caller(0)
		rootDir := filepath.Join(filepath.Dir(f), "../..")

		dataFilePath = filepath.Join(rootDir, "db.yml")
	}

	log := zerolog.Ctx(context.Background())

	data, err := os.ReadFile(dataFilePath) //nolint:gosec // No risk here
	if err != nil {
		log.Fatal().Err(err).Msg("failed to read data file")
	}

	var sourceData struct {
		Reviews []Review
	}

	err = yaml.Unmarshal(data, &sourceData)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to unmarshal data file")
	}

	_reviews = make([]*Review, len(sourceData.Reviews))

	for i, review := range sourceData.Reviews {
		_reviews[i] = &review
	}
}

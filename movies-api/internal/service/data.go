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

var _moviesOnce sync.Once
var _movies []*Movie

func Movies() []*Movie {
	_moviesOnce.Do(loadData)

	return _movies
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
		Movies []Movie
	}

	err = yaml.Unmarshal(data, &sourceData)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to unmarshal data file")
	}

	_movies = make([]*Movie, len(sourceData.Movies))

	for i, movie := range sourceData.Movies {
		_movies[i] = &movie
	}
}

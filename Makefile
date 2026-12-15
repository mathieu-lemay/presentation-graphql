MAKEFLAGS    += --always-make --warn-undefined-variables
SHELL        := /usr/bin/env bash
.SHELLFLAGS  := -e -o pipefail -c
.NOTPARALLEL :

PROJECT_ROOT ?= $(shell git rev-parse --show-toplevel)
PROJECT_NAME ?= graphql-presentation

all: run

run: build
	@docker compose up -d
	echo "GQL api is available at http://127.0.0.1:4000"

build:
	@docker compose build

compose:
	@docker compose up supergraph

lint:
	prek run --all-files

slides:
	@docker compose -f "${PROJECT_ROOT}/presentation/docker-compose.yml" up -d
	open http://127.0.0.1:8000 || echo "Slides are available at http://127.0.0.1:8000"

clean:
	@docker compose down

distclean: clean
	git clean -xdf

ARG APP_IMAGE_URL=cgr.dev/chainguard/wolfi-base
ARG APP_IMAGE_SHA=sha256:9925d3017788558fa8f27e8bb160b791e56202b60c91fbcc5c867de3175986c8
ARG GO_VERSION=1.27.0

# <== Build Image ==>
FROM golang:${GO_VERSION} AS build
  WORKDIR /src

  RUN set -eu; \
      mkdir -p -m 700 ~/.ssh; \
      echo 'github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl' >> ~/.ssh/known_hosts; \
      git config --global url.ssh://git@github.com/mime-rona/.insteadof https://github.com/mime-rona/;

# Download dependencies as a separate step to take advantage of Docker's caching.
COPY go.mod go.sum ./

RUN --mount=type=ssh \
    --mount=type=cache,target=/go/pkg/mod/ \
    go mod download;

# Copy the source files.
# Using Dockers wildcard mechanism to include directories if they exist.
COPY /cmd ./cmd
COPY /internal ./internal

# Build the application.
RUN --mount=type=cache,target=/go/pkg/mod/ \
    CGO_ENABLED=0 GOCACHE=/go/pkg/mod/ go build -o /usr/local/bin/ ./...;


# <== Application Image ==>
FROM ${APP_IMAGE_URL}@${APP_IMAGE_SHA} AS app

RUN apk add --no-cache curl

EXPOSE 8080
CMD ["api"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=2 CMD [ "curl", "-sSf", "http://127.0.0.1:8080/ready" ]

COPY db.yml /db.yml
ENV MIME_DATA_FILE_PATH=/db.yml

# Copy the executable from the "build" stage.
COPY --from=build /usr/local/bin/* /usr/local/bin/

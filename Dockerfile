# syntax=docker/dockerfile:1

# Multi-stage build for a statically linked, non-root service image.
#
# The version, commit and date are stamped into the binary through ldflags,
# matching the package-level variables in cmd/{APP}/main.go. Pass them at build
# time, e.g.:
#
#   docker build \
#     --build-arg VERSION="$(git describe --tags --always)" \
#     --build-arg COMMIT="$(git rev-parse --short HEAD)" \
#     --build-arg DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)" .

ARG GO_VERSION=1.26

FROM golang:${GO_VERSION} AS build
WORKDIR /src

# Resolve dependencies first so this layer is cached across source-only changes.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG APP=yourapp
ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath \
    -ldflags="-s -w \
      -X example.com/service-template/cmd/${APP}.version=${VERSION} \
      -X example.com/service-template/cmd/${APP}.commit=${COMMIT} \
      -X example.com/service-template/cmd/${APP}.date=${DATE}" \
    -o /out/app ./cmd/${APP}

FROM gcr.io/distroless/static-debian12:nonroot AS runtime

# gRPC and HTTP defaults from cmd/yourapp/root/env.go; documentation only.
EXPOSE 5001 5002

COPY --from=build /out/app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]

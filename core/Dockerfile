# syntax=docker/dockerfile:1
# Build context is the repository root so the shared pkg module is available.

ARG GO_VERSION=1.27.4

FROM golang:${GO_VERSION}-alpine AS builder

ENV GOWORK=off

WORKDIR /src

COPY pkg/go.mod pkg/go.sum pkg/
COPY core/go.mod core/go.sum core/

WORKDIR /src/core
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY pkg/ /src/pkg/
COPY core/ /src/core/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go tool swag init -g cmd/server/main.go -d ./,../pkg/health,../pkg/httpserver,../pkg/accesstoken -o docs --parseInternal && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/core ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM gcr.io/distroless/static-debian13:nonroot

WORKDIR /app

COPY --from=builder /out/core /out/migrate /app/

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/app/core"]

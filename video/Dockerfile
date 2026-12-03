# syntax=docker/dockerfile:1
# Build context is the repository root so the shared pkg module is available.

ARG GO_VERSION=1.27.4

FROM golang:${GO_VERSION}-alpine AS builder

ENV GOWORK=off

WORKDIR /src

COPY pkg/go.mod pkg/go.sum pkg/
COPY video/go.mod video/go.sum video/

WORKDIR /src/video
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY pkg/ /src/pkg/
COPY video/ /src/video/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/video ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM gcr.io/distroless/static-debian13:nonroot

WORKDIR /app

COPY --from=builder /out/video /out/migrate /app/

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/app/video"]

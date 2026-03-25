# syntax=docker/dockerfile:1
# Сборка с BuildKit: кэш модулей и go-build снижают шанс обрыва загрузки при повторной сборке.
# GOPROXY с запасным зеркалом и цикл повторов — против «unexpected EOF» у proxy.golang.org.
FROM golang:1.25-alpine AS builder
WORKDIR /src

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=https://proxy.golang.org,https://goproxy.io,direct \
    GOSUMDB=sum.golang.org

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum* ./

# Повторяем go mod download при сетевых сбоях; кэш /go/pkg/mod ускоряет следующие сборки.
RUN --mount=type=cache,target=/go/pkg/mod \
    set -eux; \
    i=0; \
    until go mod download; do \
      i=$((i + 1)); \
      if [ "$i" -ge 8 ]; then echo "go mod download failed after retries"; exit 1; fi; \
      echo "go mod download retry $i ..."; \
      sleep 5; \
    done

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/server /app/server
COPY migrations /app/migrations
COPY api.yaml /app/api.yaml
ENV HTTP_ADDR=:8080
ENV OPENAPI_PATH=/app/api.yaml
EXPOSE 8080
ENTRYPOINT ["/app/server"]

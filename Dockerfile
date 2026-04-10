# syntax=docker/dockerfile:1.6

# ---------- build stage ----------
FROM golang:1.23-alpine AS builder

WORKDIR /src

# Copy sources (vendored deps are under /vendor — no network access needed)
COPY . .

# Build a fully static binary from the vendored dependency tree.
# Using -mod=vendor guarantees the build is reproducible and offline.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -mod=vendor -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---------- runtime stage ----------
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=builder /out/api /app/api

USER appuser
EXPOSE 8080

ENTRYPOINT ["/app/api"]

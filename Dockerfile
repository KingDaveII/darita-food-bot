# syntax=docker/dockerfile:1

# ---------- Stage 1: build ----------
FROM golang:1.26-bookworm AS build

ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=local

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build \
      -trimpath \
      -ldflags="-s -w" \
      -o /out/darita-food-bot \
      .

RUN mkdir -p /data/sqlite
# ---------- Stage 2: runtime ----------
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/darita-food-bot /darita-food-bot
COPY --from=build --chown=65532:65532 /data /data

USER nonroot:nonroot

ENTRYPOINT ["/darita-food-bot"]
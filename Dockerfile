# syntax=docker/dockerfile:1

FROM golang:1.27.5-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mylingo ./cmd/mylingo

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/mylingo /app/mylingo
ENV LISTEN=0.0.0.0:8090 \
    DATA_DIR=/data \
    DATABASE=/data/star_typing.db \
    TTS_CACHE_DIR=/data/tts \
    TRANSLATE_OFFLINE=1
EXPOSE 8090
VOLUME ["/data"]
USER nonroot:nonroot
ENTRYPOINT ["/app/mylingo"]

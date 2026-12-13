# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY src ./src

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tm_api ./cmd/tm_api \
    && mkdir -p /app \
    && chown 65532:65532 /app

# Runtime stage
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=builder --chown=65532:65532 /app /app
COPY --from=builder /out/tm_api /app/tm_api

EXPOSE 8317
ENV ADDR="0.0.0.0:8317"
ENV CORS_ORIGIN="*"
ENV LOG_LEVEL="INFO"

CMD ["/app/tm_api"]

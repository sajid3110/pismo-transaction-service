# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /service ./cmd/service

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /service /app/service
COPY configs/ /app/configs/
ENV APP_ENV=prod
ENV CONFIG_PATH=/app/configs
EXPOSE 8080
USER nobody
ENTRYPOINT ["/app/service"]
CMD ["-env", "prod"]

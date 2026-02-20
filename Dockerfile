FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/challenge ./cmd/main.go

FROM alpine:3.22

WORKDIR /app

RUN adduser -D -g '' appuser
RUN mkdir -p /app/config

COPY --from=builder /out/challenge /app/challenge
COPY --from=builder /src/migrations /app/migrations
COPY --from=builder /src/config/config.yaml /app/config/config.yaml

USER appuser

EXPOSE 8484

ENTRYPOINT ["/app/challenge"]
CMD ["server"]

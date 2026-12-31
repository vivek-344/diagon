FROM golang:1.26.5 AS builder

WORKDIR /workspace

COPY go.work go.work.sum go.mod go.sum ./

COPY gen ./gen
COPY services/auth ./services/auth
COPY services/gateway ./services/gateway

RUN CGO_ENABLED=0 GOOS=linux go build \
    -o /out/gateway \
    ./services/gateway/cmd/server

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /out/gateway /app/gateway

EXPOSE 8080 9090

USER 65532:65532

ENTRYPOINT ["/app/gateway"]
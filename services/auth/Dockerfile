FROM golang:1.26.5 AS builder

WORKDIR /workspace

COPY go.work go.work.sum go.mod go.sum ./

COPY gen ./gen
COPY services/auth ./services/auth
COPY services/gateway ./services/gateway

RUN CGO_ENABLED=0 GOOS=linux go build \
    -o /out/auth \
    ./services/auth/cmd/server

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /out/auth /app/auth

EXPOSE 50051 9090

USER 65532:65532

ENTRYPOINT ["/app/auth"]
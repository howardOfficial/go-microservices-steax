FROM golang:1.22-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates

# Workspace выключен; сервис собирается standalone, gRPC-стабы лежат в ../../proto.
ENV GOWORK=off

COPY proto ./proto
COPY services/store-catalog-service ./services/store-catalog-service

WORKDIR /src/services/store-catalog-service
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/server /app/server

EXPOSE 8082 9082

ENTRYPOINT ["/app/server"]

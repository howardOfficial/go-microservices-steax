FROM golang:1.22-alpine AS builder

WORKDIR /src

# git — для некоторых модулей; ca-certificates — для HTTPS.
RUN apk add --no-cache git ca-certificates

# Сборка идёт из корня репозитория (context: .), workspace в образе выключен.
ENV GOWORK=off

# Кэшируем зависимости до копирования всего дерева исходников.
COPY services/api-gateway/go.mod ./services/api-gateway/go.mod
WORKDIR /src/services/api-gateway
RUN go mod download

COPY services/api-gateway/ ./

# Статический, stripped, воспроизводимый бинарник.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/server /app/server

EXPOSE 8080

ENTRYPOINT ["/app/server"]

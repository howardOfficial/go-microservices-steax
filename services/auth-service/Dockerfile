FROM golang:1.22-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates

ENV GOWORK=off

COPY services/auth-service/go.mod ./services/auth-service/go.mod
WORKDIR /src/services/auth-service
RUN go mod download

COPY services/auth-service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/server /app/server

EXPOSE 8081

ENTRYPOINT ["/app/server"]

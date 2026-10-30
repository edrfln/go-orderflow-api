# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker

FROM alpine:3.20 AS runtime-base
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
USER app

FROM runtime-base AS api
COPY --from=build /out/api /usr/local/bin/api
EXPOSE 8080
ENTRYPOINT ["api"]

FROM runtime-base AS worker
COPY --from=build /out/worker /usr/local/bin/worker
ENTRYPOINT ["worker"]

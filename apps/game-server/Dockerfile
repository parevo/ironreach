FROM golang:1.23-alpine AS build
WORKDIR /src

COPY apps/game-server/go.mod ./apps/game-server/go.mod
COPY packages/protocol/go/go.mod ./packages/protocol/go/go.mod

WORKDIR /src/apps/game-server
RUN go mod download

WORKDIR /src
COPY apps/game-server ./apps/game-server
COPY packages/protocol/go ./packages/protocol/go

WORKDIR /src/apps/game-server
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/game-server ./cmd/game-server

FROM alpine:3.20
RUN adduser -D -g '' appuser
USER appuser
COPY --from=build /bin/game-server /game-server
EXPOSE 8081 9091
ENTRYPOINT ["/game-server"]


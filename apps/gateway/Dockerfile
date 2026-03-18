FROM golang:1.23-alpine AS build
WORKDIR /src

COPY apps/gateway/go.mod ./apps/gateway/go.mod
COPY packages/protocol/go/go.mod ./packages/protocol/go/go.mod

WORKDIR /src/apps/gateway
RUN go mod download

WORKDIR /src
COPY apps/gateway ./apps/gateway
COPY packages/protocol/go ./packages/protocol/go

WORKDIR /src/apps/gateway
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/gateway ./cmd/gateway

FROM alpine:3.20
RUN adduser -D -g '' appuser
USER appuser
COPY --from=build /bin/gateway /gateway
EXPOSE 8080 9090
ENTRYPOINT ["/gateway"]


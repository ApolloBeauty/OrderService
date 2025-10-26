FROM golang:1.24-alpine AS build-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /orderservice ./cmd/service

FROM alpine:latest AS production-stage

WORKDIR /

COPY --from=build-stage /orderservice /orderservice

COPY --from=build-stage /app/static /static

EXPOSE 8080

CMD ["/orderservice"]

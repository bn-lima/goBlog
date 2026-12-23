FROM golang:1.27.4 AS build

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .    

RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM alpine:3.21

EXPOSE 3000

COPY --from=build /api /api
COPY --from=build /app/internal/migrations /internal/migrations

CMD ["/api"]
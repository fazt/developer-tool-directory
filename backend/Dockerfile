FROM golang:1.22-alpine AS build

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go mod tidy && go build -o /bin/api ./cmd/api

FROM alpine:3.20

RUN adduser -D -H appuser
USER appuser

COPY --from=build /bin/api /bin/api

EXPOSE 8080

ENTRYPOINT ["/bin/api"]

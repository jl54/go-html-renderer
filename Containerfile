FROM golang:1.26-alpine AS base

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

WORKDIR /app

RUN apk update && \
    apk add --no-cache ca-certificates git && \
    update-ca-certificates


FROM base as dev

WORKDIR /app

RUN go install github.com/air-verse/air@latest

COPY . .

ENTRYPOINT ["air"]


FROM base as builder

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o /server ./examples/site


FROM alpine:3.23 as app

WORKDIR /app

COPY --from=builder /server /app/server

EXPOSE 8080

CMD ["/app/server"]

FROM golang:1.26-alpine as builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN GOOS=linux go build -o /app/commenttree ./cmd/commenttree

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/commenttree /app/commenttree
COPY config /app/config
COPY frontend /app/frontend

EXPOSE 8080

ENTRYPOINT ["/app/commenttree"]


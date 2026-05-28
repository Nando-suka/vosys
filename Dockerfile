FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o voting-system .

FROM alpine:3.20

WORKDIR /app
RUN adduser -D appuser

COPY --from=builder /app/voting-system /app/voting-system
COPY --from=builder /app/web /app/web

EXPOSE 8080
USER appuser

CMD ["/app/voting-system"]

FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/api

FROM alpine:3.21
WORKDIR /app

COPY --from=builder /app/server /app/server
COPY migrations /app/migrations
RUN mkdir -p /app/uploads

ENV MIGRATIONS_PATH=file:///app/migrations
EXPOSE 8080

CMD ["sh", "-c", "/app/server migrate up && /app/server seed && /app/server serve"]
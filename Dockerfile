# ---- build
FROM golang:1.26-alpine AS build
WORKDIR /src

# go.sum must exist (run `go mod tidy` once after cloning).
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---- runtime: small static image, runs as a non-root user 
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/api /app/api
COPY migrations /app/migrations

ENV MIGRATIONS_PATH=file:///app/migrations
USER nonroot:nonroot
EXPOSE 8080

# Subcommands: serve (default), migrate up|down|version, seed, healthcheck.
ENTRYPOINT ["/app/api"]
CMD ["serve"]
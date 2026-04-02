# --- 1. BUILDER STAGE ---
FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./app/main.go

# --- 2. FINAL STAGE ---
FROM alpine:3.19
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata postgresql-client && update-ca-certificates
COPY migrations ./migrations
COPY docs ./docs
COPY scripts/wait-for-postgres.sh /usr/local/bin/wait-for-postgres.sh
RUN chmod +x /usr/local/bin/wait-for-postgres.sh
COPY --from=builder /out/api ./main
EXPOSE 8080
CMD ["wait-for-postgres.sh", "./main"]

# Build stage
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /todoai ./cmd/server/main.go

# Run stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /todoai .
COPY web/templates ./web/templates
COPY migrations ./migrations
EXPOSE 8080
CMD ["/app/todoai"]
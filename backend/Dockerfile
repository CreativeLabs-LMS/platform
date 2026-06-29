FROM golang:1.26.4-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /worker ./cmd/worker

FROM alpine:3.20
RUN apk add --no-cache ca-certificates postgresql-client bash
WORKDIR /app
COPY --from=builder /server .
COPY --from=builder /worker .
COPY migrations /migrations
COPY backend/scripts/run-migrations.sh /app/run-migrations.sh
RUN chmod +x /app/run-migrations.sh
EXPOSE 8080
CMD ["./server"]

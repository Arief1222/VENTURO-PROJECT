FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Ensure go.sum is fully populated after copying sources
RUN go mod download && go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/main.go

# Install golang-migrate
RUN go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

FROM alpine:latest

WORKDIR /root/

RUN apk --no-cache add ca-certificates tzdata
RUN cp /usr/share/zoneinfo/Asia/Jakarta /etc/localtime
RUN echo "Asia/Jakarta" > /etc/timezone

COPY --from=builder /app/main .
COPY --from=builder /app/.env.example .env
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /go/bin/migrate ./migrate

# Create startup script
RUN echo '#!/bin/sh' > /root/start.sh && \
    echo 'echo "Running database migrations..."' >> /root/start.sh && \
    echo 'DB_URL="mysql://${DB_USER}:${DB_PASSWORD}@tcp(${DB_HOST}:${DB_PORT})/${DB_NAME}"' >> /root/start.sh && \
    echo './migrate -path ./migrations -database "$DB_URL" -verbose up' >> /root/start.sh && \
    echo 'echo "Starting application..."' >> /root/start.sh && \
    echo './main' >> /root/start.sh && \
    chmod +x /root/start.sh

EXPOSE 80

CMD ["./start.sh"]

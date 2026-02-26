# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Required for downloading private/public Go modules in alpine images.
RUN apk add --no-cache git

# Cache dependencies first.
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build API binary.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/dayne-be ./cmd/api

# Runtime stage
FROM alpine:3.20

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata && \
    addgroup -S dayne && \
    adduser -S dayne -G dayne

COPY --from=builder /out/dayne-be ./dayne-be

USER dayne

EXPOSE 8080

CMD ["./dayne-be"]

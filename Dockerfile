FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY main.go .
COPY go.mod .

RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o app main.go

FROM alpine:latest

# Install ca-certificates for HTTPS requests if needed
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/app .

# Set custom stop signal to SIGUSR1 instead of default SIGTERM
STOPSIGNAL SIGUSR1

EXPOSE 8080

CMD ["./app"]
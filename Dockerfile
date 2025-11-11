# Build the Go binary
FROM golang:1.13 AS builder
WORKDIR /app
COPY . .
RUN go mod tidy

# Run unit tests before building the binary
RUN go test -v ./...

RUN go build -o server .

# Run the binary with a minimal image
FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/server .
COPY devices.csv .
EXPOSE 6733
CMD ["./server"]

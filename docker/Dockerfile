FROM rust:1.78-alpine AS rust-builder

WORKDIR /app/rust-validator

# Copy Cargo files
COPY rust-validator/Cargo.toml .
COPY rust-validator/Cargo.lock .
COPY rust-validator/src ./src

# Build static library
RUN rustup target add x86_64-unknown-linux-musl && \
    cargo build --release --target x86_64-unknown-linux-musl


# Builder stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache \
    gcc \
    g++ \
    musl-dev \
    linux-headers

# Copy Go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Copy Rust static library
COPY --from=rust-builder /app/rust-validator/target/x86_64-unknown-linux-musl/release/liblog_validator.a /usr/lib/
COPY rust-validator/log_validator.h /usr/include/

# Build Go binaries with CGO
RUN CGO_ENABLED=1 GOOS=linux go build -a -o collector ./cmd/collector
RUN CGO_ENABLED=1 GOOS=linux go build -a -o coordinator ./cmd/coordinator


# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binaries
COPY --from=builder /app/collector .
COPY --from=builder /app/coordinator .

# Copy entrypoint
COPY entrypoint.sh .
RUN chmod +x entrypoint.sh

EXPOSE 8080

CMD ["./entrypoint.sh"]
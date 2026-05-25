# ---- Stage 1: Build the Go binary ----
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o coderunner .

# ---- Stage 2: Runtime image ----
# Use Debian slim so we can install Python, Node, GCC, G++, and Java.
FROM debian:bookworm-slim

# Install all language runtimes in one layer to keep the image lean.
RUN apt-get update && apt-get install -y --no-install-recommends \
    python3 \
    nodejs \
    bash \
    gcc \
    g++ \
    default-jdk \
    ca-certificates \
  && rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/coderunner /usr/local/bin/coderunner

EXPOSE 8080

ENTRYPOINT ["coderunner"]
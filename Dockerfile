FROM golang:1.23.1 AS builder

# Install Node.js (for Vite)
RUN apt-get update && apt-get install -y curl \
    && curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
    && apt-get install -y nodejs \
    && npm install -g npm@latest \
    && apt-get clean && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

COPY .env.example .env

WORKDIR /app
RUN npm ci
RUN npm run build

WORKDIR /app
RUN CGO_ENABLED=0 GOOS=linux go build -o /richmond-paper-supply-website

FROM debian:bullseye-slim

# Copy Go binary
COPY --from=builder /richmond-paper-supply-website /richmond-paper-supply-website

# Copy public folder (frontend build)
COPY --from=builder /app/dist /app/dist

WORKDIR /app

# Expose port if needed
EXPOSE 4000

# Run the Go binary
CMD ["/richmond-paper-supply-website"]

# Stage 1: Build the application
FROM golang:1.24 as builder

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum files to the working directory
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the application binary
RUN go build -o app ./cmd

# Stage 2: Run the application in a minimal image
FROM debian:bookworm-slim

# Set the working directory
WORKDIR /app

# Copy the application binary from the builder stage
COPY --from=builder /app/app .

# Expose the application port
EXPOSE 3033

# Placeholder for environment variables
ENV DB_HOST=dpg-cv7mrqaj1k6c739g604g-a.oregon-postgres.render.com
ENV DB_PORT=5432
ENV DB_USER=sandoval
ENV DB_PASSWORD=joMuG4Dx1CfooedaEraYMMIBD7yV2wVY
ENV DB_NAME=medical_db_6jt7
ENV DB_TIMEZONE=UTC

# Entry point
COPY ./docker/api/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]

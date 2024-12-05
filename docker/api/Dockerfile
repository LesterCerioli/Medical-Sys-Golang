# Use the base image
FROM golang:1.23.3-alpine

# Set the working directory
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Set the working directory to cmd
WORKDIR /app/cmd

# Build the application
RUN go build -o main .

# Expose the port the app runs on
EXPOSE 3033

# Command to run the executable
CMD ["./main"]

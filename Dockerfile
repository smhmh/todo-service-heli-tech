FROM golang:1.24.4-alpine

WORKDIR /app

# Leverage build cache for dependencies
COPY src/go.mod src/go.sum ./
RUN go mod download

# Copy the source code
COPY src /src
RUN mv /src/* . && rm -r /src

# Build the go app
RUN go build .
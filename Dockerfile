# Build the app
FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o main .

# Run the app
FROM alpine:3.25
WORKDIR /app
COPY --from=builder /app/main/ .
EXPOSE 3000
CMD ["./main"]
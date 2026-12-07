
# Stage 1: Build the Go application
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# Stage 2: Create a lightweight runtime image
FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8081

CMD ["./server"]

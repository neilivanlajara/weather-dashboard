# Stage 1: build
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o weather-dashboard .

# Stage 2: immagine finale minimale (niente Go toolchain)
FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/weather-dashboard .
EXPOSE 8080
CMD ["./weather-dashboard"]

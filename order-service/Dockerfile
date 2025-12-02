FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
WORKDIR /app/order-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/order-service ./cmd/order-service

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/order-service /bin/order-service
ENTRYPOINT ["/bin/order-service"]

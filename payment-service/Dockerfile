FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
WORKDIR /app/payment-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/payment-service ./cmd/payment-service

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/payment-service /bin/payment-service
ENTRYPOINT ["/bin/payment-service"]

FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
WORKDIR /app/product-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/product-service ./cmd/product-service

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/product-service /bin/product-service
ENTRYPOINT ["/bin/product-service"]

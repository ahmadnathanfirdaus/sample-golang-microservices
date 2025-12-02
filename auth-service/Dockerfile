FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
WORKDIR /app/auth-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/auth-service ./cmd/auth-service

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/auth-service /bin/auth-service
ENTRYPOINT ["/bin/auth-service"]

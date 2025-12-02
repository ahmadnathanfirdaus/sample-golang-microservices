FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
WORKDIR /app/user-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/user-service ./cmd/user-service

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/user-service /bin/user-service
ENTRYPOINT ["/bin/user-service"]

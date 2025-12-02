module github.com/example/golang-microservices/gateway

go 1.21

require (
	github.com/example/golang-microservices/auth-service v0.0.0
	github.com/example/golang-microservices/order-service v0.0.0
	github.com/example/golang-microservices/payment-service v0.0.0
	github.com/example/golang-microservices/product-service v0.0.0
	github.com/go-chi/chi/v5 v5.0.11
	github.com/go-chi/cors v1.2.1
	google.golang.org/grpc v1.66.0
)

require (
	golang.org/x/net v0.26.0 // indirect
	golang.org/x/sys v0.21.0 // indirect
	golang.org/x/text v0.16.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240604185151-ef581f913117 // indirect
	google.golang.org/protobuf v1.34.1 // indirect
)

replace github.com/example/golang-microservices/auth-service => ../auth-service

replace github.com/example/golang-microservices/order-service => ../order-service

replace github.com/example/golang-microservices/payment-service => ../payment-service

replace github.com/example/golang-microservices/product-service => ../product-service

replace github.com/example/golang-microservices/pkg => ../pkg

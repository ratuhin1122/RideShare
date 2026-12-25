module github.com/ratuhin1122/RideShare/services/api-gateway

go 1.22

require (
	github.com/gorilla/websocket v1.5.3
	github.com/ratuhin1122/RideShare/services/driver v0.0.0
	github.com/ratuhin1122/RideShare/services/trip v0.0.0
	github.com/ratuhin1122/RideShare/shared v0.0.0
	github.com/stripe/stripe-go/v81 v81.4.0
	google.golang.org/grpc v1.70.0
)

require (
	github.com/rabbitmq/amqp091-go v1.10.0 // indirect
	golang.org/x/net v0.32.0 // indirect
	golang.org/x/sys v0.28.0 // indirect
	golang.org/x/text v0.21.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20241202173237-19429a94021a // indirect
	google.golang.org/protobuf v1.36.6 // indirect
)

replace github.com/ratuhin1122/RideShare/services/trip => ../trip

replace github.com/ratuhin1122/RideShare/services/driver => ../driver

replace github.com/ratuhin1122/RideShare/shared => ../../shared

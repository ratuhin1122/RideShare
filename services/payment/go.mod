module github.com/ratuhin1122/RideShare/services/payment

go 1.22

require (
	github.com/ratuhin1122/RideShare/shared v0.0.0
	github.com/stripe/stripe-go/v81 v81.4.0
)

require github.com/rabbitmq/amqp091-go v1.10.0 // indirect

replace github.com/ratuhin1122/RideShare/shared => ../../shared

module almacenamiento

go 1.24.5

require github.com/streadway/amqp v1.1.0

require (
	example.com/serviciosAudio v0.0.0
	github.com/tcolgate/mp3 v0.0.0-20170426193717-e79c5a46d300
	google.golang.org/grpc v1.79.3
)

require (
	github.com/rs/cors v1.11.1 // indirect
	golang.org/x/net v0.48.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
	golang.org/x/text v0.32.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20251202230838-ff82c1b0f217 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
)

replace example.com/serviciosAudio => ../serviciosAudio

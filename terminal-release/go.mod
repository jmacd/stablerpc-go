module google.golang.org/grpc

go 1.26

require (
	go.stablerpc.io/grpc v1.79.1
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250115164207-1a7da9e5054f
)

require (
	golang.org/x/net v0.34.0 // indirect
	golang.org/x/sys v0.29.0 // indirect
	golang.org/x/text v0.21.0 // indirect
	google.golang.org/protobuf v1.36.4 // indirect
)

replace go.stablerpc.io/grpc => ../output

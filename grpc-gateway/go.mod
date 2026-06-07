module github.com/misbakhul29/grpc-gateway

go 1.26.3

require (
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.29.0
	github.com/joho/godotenv v1.5.1
	github.com/misbakhul29/proto-contracts v0.0.0-00010101000000-000000000000
	go.uber.org/zap v1.28.0
	google.golang.org/grpc v1.81.1
	google.golang.org/protobuf v1.36.11
)

require (
	go.uber.org/multierr v1.10.0 // indirect
	golang.org/x/net v0.55.0 // indirect
	golang.org/x/sys v0.45.0 // indirect
	golang.org/x/text v0.37.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260526163538-3dc84a4a5aaa // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260526163538-3dc84a4a5aaa // indirect
)

replace github.com/misbakhul29/proto-contracts => ../proto

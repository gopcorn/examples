module github.com/gopcorn/examples/separate

go 1.27.1

require (
	github.com/gopcorn/examples/shop v0.0.0
	github.com/gopcorn/kernel/client v1.1.2
)

require (
	github.com/gopcorn/kernel/proto v1.1.0 // indirect
	github.com/gopcorn/kernel/sdk v1.1.0 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
	google.golang.org/grpc v1.85.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/gopcorn/examples/shop => ../../shop

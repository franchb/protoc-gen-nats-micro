module example

go 1.27.0

toolchain go1.27.5

require (
	github.com/franchb/protoc-gen-nats-micro v0.0.0-00010101000000-000000000000
	github.com/google/uuid v1.6.0
	github.com/nats-io/nats.go v1.56.0
	google.golang.org/genproto/googleapis/api v0.0.0-20261208174415-ec42e8b014cb
	google.golang.org/protobuf v1.37.0-rc.1
)

require (
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/nats-io/nkeys v0.5.1 // indirect
	github.com/nats-io/nuid v1.0.1 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/franchb/protoc-gen-nats-micro => ../../

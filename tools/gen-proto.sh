export PATH=$PWD/bin:$PWD/go/bin:$PATH
protoc -I libs/protos \
  -I bin/include \
  --go_out=libs/protos --go_opt=paths=source_relative \
  --go-grpc_out=libs/protos --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=libs/protos --grpc-gateway_opt=paths=source_relative \
  libs/protos/greeter/greeter.proto

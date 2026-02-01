package main

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/cyberowl/cyberowl-cloud/libs/protos/greeter"
	"github.com/cyberowl/cyberowl-cloud/libs/utils/pkg/logger"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Server implements the Greeter gRPC service
type server struct {
	greeter.UnimplementedGreeterServiceServer
}

func (s *server) SayHello(ctx context.Context, in *greeter.HelloRequest) (*greeter.HelloReply, error) {
	logger.Info(fmt.Sprintf("Received: %v", in.GetName()))
	return &greeter.HelloReply{Message: "Hello " + in.GetName()}, nil
}

func main() {
	// 1. Start gRPC Server
	lis, err := net.Listen("tcp", ":9091")
	if err != nil {
		logger.Info("Failed to listen: " + err.Error())
		return
	}

	s := grpc.NewServer()
	greeter.RegisterGreeterServiceServer(s, &server{})
	logger.Info("Serving gRPC on 0.0.0.0:9091")
	go func() {
		if err := s.Serve(lis); err != nil {
			logger.Info("Failed to serve gRPC: " + err.Error())
		}
	}()

	// 2. Start HTTP Gateway
	conn, err := grpc.Dial("127.0.0.1:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Info("Failed to dial server: " + err.Error())
		return
	}

	gwmux := runtime.NewServeMux()
	// Register Greeter
	err = greeter.RegisterGreeterServiceHandler(context.Background(), gwmux, conn)
	if err != nil {
		logger.Info("Failed to register gateway: " + err.Error())
		return
	}

	gwServer := &http.Server{
		Addr:    ":8090",
		Handler: gwmux,
	}

	logger.Info("Serving HTTP on 0.0.0.0:8090")
	if err := gwServer.ListenAndServe(); err != nil {
		logger.Info("Failed to serve HTTP: " + err.Error())
	}
}

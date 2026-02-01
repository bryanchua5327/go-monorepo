package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/cyberowl/cyberowl-cloud/libs/protos/greeter"
	"github.com/cyberowl/cyberowl-cloud/libs/utils/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to Greeter Service (gRPC)
	conn, err := grpc.Dial("127.0.0.1:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Info("Did not connect: " + err.Error())
		return
	}
	defer conn.Close()
	c := greeter.NewGreeterServiceClient(conn)

	http.HandleFunc("/call", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "World"
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		// Call gRPC
		resp, err := c.SayHello(ctx, &greeter.HelloRequest{Name: name})
		if err != nil {
			http.Error(w, "gRPC Error: "+err.Error(), 500)
			return
		}

		logger.Info("Greeting: " + resp.GetMessage())
		fmt.Fprintf(w, "Caller received from Greeter: %s", resp.GetMessage())
	})

	logger.Info("Caller Service listening on :8091")
	http.ListenAndServe(":8091", nil)
}

package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-08/app/gen"
)

const (
	restURL       = "http://localhost:8130/shipments/"
	grpcURL       = "localhost:50051"
	requestsCount = 1000
)

func benchREST() time.Duration {
	client := &http.Client{}
	start := time.Now()

	for i := 0; i < requestsCount; i++ {
		body := []byte(fmt.Sprintf(`{"name":"name_%d"}`, i))

		req, err := http.NewRequest(http.MethodPost, restURL, bytes.NewBuffer(body))
		if err != nil {
			panic(err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			panic(err)
		}

		_, err = io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			panic(err)
		}
	}

	return time.Since(start)
}

func benchGRPC() time.Duration {
	conn, err := grpc.Dial(grpcURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client := gen.NewItemsServiceClient(conn)
	start := time.Now()

	for i := 0; i < requestsCount; i++ {
		_, err := client.CreateItem(context.Background(), &gen.CreateItemRequest{
			Id:   int64(i),
			Name: fmt.Sprintf("item_%d", i),
		})
		if err != nil {
			panic(err)
		}
	}

	return time.Since(start)
}

func main() {
	restDuration := benchREST()
	grpcDuration := benchGRPC()

	fmt.Printf("REST 1000 requests: %v\n", restDuration)
	fmt.Printf("gRPC 1000 requests: %v\n", grpcDuration)

	if grpcDuration < restDuration {
		fmt.Println("gRPC is faster in this benchmark")
	} else {
		fmt.Println("REST is faster in this benchmark")
	}
}

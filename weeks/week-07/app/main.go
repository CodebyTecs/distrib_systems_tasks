package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-07/app/gen"
	"google.golang.org/grpc"
)

type server struct {
	gen.UnimplementedUserServiceServer
}

func (s *server) CreateUser(ctx context.Context, req *gen.CreateUserRequest) (*gen.CreateUserResponse, error) {
	message := fmt.Sprintf("user created: id=%d, name=%s", req.Id, req.Name)

	return &gen.CreateUserResponse{
		Message: message,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	gen.RegisterUserServiceServer(grpcServer, &server{})

	log.Println("gRPC server started on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

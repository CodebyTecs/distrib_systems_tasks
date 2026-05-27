package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-08/app/gen"
)

type server struct {
	gen.UnimplementedItemsServiceServer
	items []gen.Item
}

func newServer() *server {
	return &server{
		items: []gen.Item{
			{Id: 1, Name: "item_1"},
			{Id: 2, Name: "item_2"},
			{Id: 3, Name: "item_3"},
			{Id: 4, Name: "item_4"},
			{Id: 5, Name: "item_5"},
		},
	}
}

func (s *server) CreateItem(ctx context.Context, req *gen.CreateItemRequest) (*gen.CreateItemResponse, error) {
	item := gen.Item{
		Id:   req.Id,
		Name: req.Name,
	}

	s.items = append(s.items, item)

	return &gen.CreateItemResponse{
		Result: fmt.Sprintf("item created: id=%d, name=%s, sku=%s", req.Id, req.Name),
	}, nil
}

func (s *server) StreamItems(req *gen.StreamItemsRequest, stream gen.ItemsService_StreamItemsServer) error {
	count := int(req.Count)

	if count <= 0 || count > len(s.items) {
		count = len(s.items)
	}

	for i := 0; i < count; i++ {
		item := s.items[i]

		err := stream.Send(&gen.Item{
			Id:   item.Id,
			Name: item.Name,
		})
		if err != nil {
			return err
		}

		time.Sleep(200 * time.Millisecond)
	}

	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	gen.RegisterItemsServiceServer(grpcServer, newServer())

	log.Println("gRPC server started on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

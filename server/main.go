package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "main/go_protocol_buffer"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedOrderServiceServer
}

func (s *server) GetTotal(ctx context.Context, in *pb.OrderRequest) (*pb.OrderResponse, error) {
	const unitPrice = 500
	total := in.Quantity * unitPrice
	log.Printf("Received order: %d items", in.Quantity)
	return &pb.OrderResponse{TotalPrice: total}, nil
}

func main() {
	lis, err := net.Listen("tcp", "0.0.0.0:8000")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterOrderServiceServer(s, &server{})
	log.Println("Server running on 0.0.0.0:8000")
	fmt.Println("Server running on 127.0.0.1:8000")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

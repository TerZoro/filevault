package main

import (
	"context"
	pb "filevault/auth-service/auth-proto"
	"flag"
	"fmt"
	"log"
	"net"

	db "filevault/auth-service/database"

	"google.golang.org/grpc"
)

var (
	port = flag.Int("port", 8050, "The auth-server port")
)

type server struct {
	pb.UnimplementedAuthServiceServer
}

func (s *server) Register(_ context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	log.Printf("Received: %v", req.GetUsername())
	return &pb.RegisterResponse{UserID: "1", Token: "1"}, nil
}

func (s *server) Login(_ context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	log.Printf("Received: %v", req.GetIdentifier())
	return &pb.LoginResponse{UserID: "2", Token: "11"}, nil
}

func (s *server) Validate(_ context.Context, req *pb.ValidateRequest) (*pb.ValidateResponse, error) {
	log.Printf("Received: %v", req.GetToken())
	return &pb.ValidateResponse{IsValid: true, UserID: "1"}, nil
}

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	db.Init("auth-service/server/.env")

	s := grpc.NewServer()
	pb.RegisterAuthServiceServer(s, &server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

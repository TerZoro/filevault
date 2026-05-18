package main

import (
	"context"
	pb "filevault/auth-service/auth-proto"
	"flag"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultIdent = "master.top@gmail.com"
)

var (
	addr       = flag.String("addr", "localhost:8050", "The address to connect to auth-service")
	Identifier = flag.String("identifier", defaultIdent, "Identifier to log in")
)

func main() {
	flag.Parse()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	defer conn.Close()
	c := pb.NewAuthServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	r, err := c.Login(ctx, &pb.LoginRequest{Identifier: *Identifier, Password: "Hello Ali"})
	if err != nil {
		log.Fatalf("failed to login: %v", err)
	}

	log.Printf("Authentification...: %s", r.GetUserID())

}

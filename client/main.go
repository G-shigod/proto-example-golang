package main

import (
	"log"
	"os"

	pb "github.com/G-shigod/grpc-demo/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	port = ":8080"
)

func main() {
	conn, err := grpc.NewClient("localhost"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to establish client connection: %v", err)
		os.Exit(1)
	}
	defer conn.Close()

	client := pb.NewGreetServiceClient(conn)

	names := &pb.NamesList{
		Names: []string{" Zhinya", " Sikosh", " Anchous"},
	}

	// callSayHelloServerStream(client, names)
	// callSayHelloClientStreaming(client, names)
	callHelloBidirectionalStream(client, names)
}

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	pb "github.com/urie96/assistant/xiaozhi-server/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	vad_sock_path := os.Getenv("VAD_SOCK_PATH")
	if vad_sock_path == "" {
		panic("VAD_SOCK_PATH not set")
	}
	conn, err := grpc.NewClient("unix://"+vad_sock_path, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewVADServiceClient(conn)

	// Contact the server and print out its response.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	stream, err := c.Detect(ctx)
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}
	stream.Send(&pb.DetectRequest{
		Encode: 1,
	})
	stream.CloseSend()
	resp, err := stream.Recv()
	if err != nil {
		panic(err)
	}
	fmt.Println(resp)
}

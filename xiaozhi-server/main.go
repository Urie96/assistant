/*
 *
 * Copyright 2015 gRPC authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

// Package main implements a client for Greeter service.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	pb "github.com/urie96/assistant/proto/vad"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Set up a connection to the server.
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
		AudioEncode: 1,
	})
	stream.CloseSend()
	resp, err := stream.Recv()
	if err != nil {
		panic(err)
	}
	fmt.Println(resp)
}

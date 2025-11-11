package main

import (
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"

	"github.com/urie96/assistant/proto/vad"
)

func main() {
	sock_path := os.Getenv("VAD_SOCK_PATH")
	if sock_path == "" {
		panic("VAD_SOCK_PATH not set")
	}
	lis, err := net.Listen("unix", sock_path)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	grpcServer := grpc.NewServer()
	vad.RegisterVADServiceServer(grpcServer, &VadServer{})

	setupGracefulShutdown(grpcServer, sock_path)

	slog.Info("server listening", "addr", sock_path)
	err = grpcServer.Serve(lis)
	if err != nil {
		panic(err)
	}
}

func setupGracefulShutdown(server *grpc.Server, socketPath string) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-stop
		log.Println("Shutting down server...")
		server.GracefulStop()
		if err := os.Remove(socketPath); err != nil {
			log.Printf("Failed to remove socket file: %v", err)
		}
		log.Println("Server stopped gracefully")
	}()
}

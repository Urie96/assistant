package main

import (
	"log/slog"

	"github.com/urie96/assistant/proto/vad"
	"github.com/urie96/assistant/util/streams"
	"google.golang.org/grpc"
)

type VadServer struct {
	vad.UnsafeVADServiceServer
}

// Detect implements vad.VADServiceServer.
func (v *VadServer) Detect(stream grpc.BidiStreamingServer[vad.DetectRequest, vad.DetectResponse]) error {
	err := streams.Consume(stream, func(chunk *vad.DetectRequest) error {
		stream.Send(&vad.DetectResponse{
			Prob: 1,
		})
		return nil
	})
	if err != nil {
		slog.Error("[Detect]stream error", "err", err)
		return err
	}
	return nil
}

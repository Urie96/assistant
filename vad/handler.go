package main

import (
	"log/slog"

	"github.com/streamer45/silero-vad-go/speech"
	"github.com/urie96/assistant/proto/vad"
	"github.com/urie96/assistant/util/streams"
	"github.com/urie96/assistant/vad/config"
	"google.golang.org/grpc"
)

type VadServer struct {
	vad.UnsafeVADServiceServer
}

// Detect implements vad.VADServiceServer.
func (v *VadServer) Detect(stream grpc.BidiStreamingServer[vad.DetectRequest, vad.DetectResponse]) error {
	var decoder *speech.Detector

	err := streams.Consume(stream, func(chunk *vad.DetectRequest) error {
		if decoder == nil {
			var err error
			decoder, err = speech.NewDetector(speech.DetectorConfig{
				ModelPath:  config.SILERO_VAD_MODEL_PATH,
				SampleRate: int(chunk.SampleRate),
				LogLevel:   speech.LogLevelInfo,
				Threshold:  0.5, // useless
			})
			if err != nil {
				slog.Error("[Detect]NewDetector error", "err", err)
				return err
			}
		}
		var pcm []byte
		switch chunk.Encode {
		case vad.AudioEncode_PCM:
			pcm = chunk.Data
		case vad.AudioEncode_OPUS:
			// TODO: opus
		}
		prob, err := decoder.InferFromBytes(pcm)
		if err != nil {
			slog.Error("[Detect]InferFromBytes error", "err", err)
			return err
		}
		err = stream.Send(&vad.DetectResponse{
			Prob: prob,
		})
		if err != nil {
			slog.Error("[Detect]Send error", "err", err)
		}
		return nil
	})
	if err != nil {
		slog.Error("[Detect]stream error", "err", err)
		return err
	}
	return nil
}

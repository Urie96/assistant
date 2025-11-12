# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Environment

This project uses **Nix** for development environment management with **direnv** integration:

```bash
# Setup development environment (automatically loads .envrc)
direnv allow

# Manual Nix shell entry
nix-shell
```

The environment provides:
- Go toolchain
- Protocol Buffers compiler and generators
- Python with gRPC tools
- ONNX runtime dependencies for Silero VAD model

## Build System

### Protocol Buffer Generation

Generate gRPC code from protobuf definitions:

```bash
# Generate Python gRPC client code
just gen

# Or manually:
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative "./proto/vad.proto"
python -m grpc_tools.protoc -I ./proto/ --python_out=./silero-vad-rpc --pyi_out=./silero-vad-rpc --grpc_python_out=./silero-vad-rpc "./proto/vad.proto"
```

### Building and Running

```bash
# Build VAD server
cd vad && go build -o vad .

# Run VAD server (listens on Unix socket)
./vad

# Run example client
cd xiaozhi-server && go run main.go

# Run Python client
cd silero-vad-rpc && python -m silero_vad_rpc
```

## Architecture

This is a **Voice Activity Detection (VAD) microservice** built with gRPC streaming:

### Core Components

1. **VAD Server** (`vad/`): Go-based gRPC server implementing Silero VAD model
   - `main.go`: Unix socket server setup with graceful shutdown
   - `handler.go`: Streaming VAD detection using bidirectional gRPC
   - `config/env.go`: Environment variable configuration

2. **Protocol Definitions** (`proto/vad.proto`):
   - Defines `VAD` service with streaming `Detect` RPC
   - Supports PCM and OPUS audio encoding
   - Returns real-time voice activity probability scores

3. **Client Examples**:
   - `xiaozhi-server/main.go`: Go client demonstrating Unix socket connection
   - `silero-vad-rpc/`: Python gRPC client with generated protobuf code

4. **Utilities** (`util/streams/`):
   - Generic stream processing utilities for handling gRPC streams
   - Provides functional-style stream operations (Map, Consume, OnEOF)

### Communication Pattern

- **Unix Socket Communication**: Server listens on `VAD_SOCK_PATH` environment variable
- **Bidirectional Streaming**: Client sends audio chunks, server returns probability scores
- **Audio Processing**: Supports real-time PCM audio with configurable sample rates
- **Model Integration**: Uses Silero VAD ONNX model via `github.com/streamer45/silero-vad-go`

### Environment Variables

Required environment variables:
- `VAD_SOCK_PATH`: Unix socket path for VAD server
- `SILERO_VAD_MODEL_PATH`: Path to Silero VAD ONNX model file

### Go Workspace

This is a **Go workspace** project with modules:
- `./proto`: Protocol buffer definitions and generated Go code
- `./vad`: VAD server implementation
- `./xiaozhi-server`: Example client application
- `./util`: Shared streaming utilities

## Key Implementation Details

- The VAD server uses **stream processing** with lazy initialization of the Silero detector
- **Graceful shutdown** includes Unix socket cleanup
- **Configurable sample rates** for different audio inputs
- **Future OPUS support** planned (currently PCM only)
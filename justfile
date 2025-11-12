gen:
    protoc -I ./proto --go_out=./xiaozhi-server/pb --go_opt=paths=source_relative --go-grpc_out=./xiaozhi-server/pb --go-grpc_opt=paths=source_relative "./proto/vad.proto"
    python -m grpc_tools.protoc -I ./proto/ --python_out=./silero-vad-rpc --pyi_out=./silero-vad-rpc --grpc_python_out=./silero-vad-rpc "./proto/vad.proto"

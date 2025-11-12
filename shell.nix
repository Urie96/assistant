let
  pkgs = (import "${(builtins.getEnv "HOME")}/nix" { }).pkgs;
  customPython = pkgs.python3.withPackages (p: with p; [ grpcio-tools ]);
in
pkgs.mkShellNoCC {
  packages = with pkgs; [
    customPython
    protobuf
    protoc-gen-go
    protoc-gen-go-grpc
    latest.buf
  ];
  env = { };
  shellHook = ''
    export VAD_SOCK_PATH=$PWD/vad.sock
    export SILERO_VAD_MODEL_PATH=$PWD/models/silero_vad.onnx
  '';
}

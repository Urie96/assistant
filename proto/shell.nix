let
  pkgs = (import "${(builtins.getEnv "HOME")}/nix" { }).pkgs;
in
pkgs.mkShellNoCC {
  packages = with pkgs; [
    protobuf
    protoc-gen-go
    protoc-gen-go-grpc
    latest.buf
  ];
  env = { };
  shellHook = '''';
}

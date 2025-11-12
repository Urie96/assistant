package config

import "os"

var (
	VAD_SOCK_PATH         = mustGetEnv("VAD_SOCK_PATH")
	SILERO_VAD_MODEL_PATH = mustGetEnv("SILERO_VAD_MODEL_PATH")
)

func mustGetEnv(name string) string {
	val := os.Getenv("VAD_SOCK_PATH")
	if val == "" {
		panic(name + " not set")
	}
	return val
}

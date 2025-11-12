import os

VAD_SOCK_PATH: str = os.getenv("VAD_SOCK_PATH", "")

if VAD_SOCK_PATH == "":
    raise Exception("VAD_SOCK_PATH is not set")

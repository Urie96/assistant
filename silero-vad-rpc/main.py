import logging
import signal
from concurrent import futures
from typing import Iterable, overload

import grpc
from config import VAD_SOCK_PATH
from vad_pb2 import DetectRequest, DetectResponse
from vad_pb2_grpc import VADServiceServicer, add_VADServiceServicer_to_server


class VADService(VADServiceServicer):
    def __init__(self):
        pass

    def Detect(self, request_iterator: Iterable[DetectRequest], context):
        for audio_chunk in request_iterator:
            print(audio_chunk)
            yield DetectResponse(prob=0.1)


def serve():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))
    add_VADServiceServicer_to_server(VADService(), server)
    server.add_insecure_port("unix://" + VAD_SOCK_PATH)
    server.start()
    logging.info("Server started on " + VAD_SOCK_PATH)

    # 优雅关闭处理
    def graceful_shutdown(signum, frame):
        logging.info("Received shutdown signal")

        # 停止接受新请求
        server.stop(5)  # 5秒优雅关闭期

        logging.info("Server shutdown completed")

    # 注册信号处理
    signal.signal(signal.SIGINT, graceful_shutdown)
    signal.signal(signal.SIGTERM, graceful_shutdown)

    # 等待服务器关闭
    try:
        server.wait_for_termination()
    except KeyboardInterrupt:
        graceful_shutdown(None, None)


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    serve()

import logging
import signal
from concurrent import futures

import grpc
from grpc_health.v1 import health, health_pb2_grpc

import prediction_pb2 as pb
import prediction_pb2_grpc as rpc
from predictor.analyze import get_car_info, get_photos, get_sells, graph_build


class PredictionService(rpc.PredictionServiceServicer):
    def Predict(self, request, context):
        args = (request.make, request.model, request.year, request.hp,
                request.body, request.yearsell, request.odometer, request.color)
        try:
            price = get_car_info(*args)
        except ValueError as exc:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, str(exc))
        if price <= 0:
            context.abort(grpc.StatusCode.OUT_OF_RANGE, "no positive estimate for these inputs")
        return pb.PredictResponse(
            price=price, sell_count=get_sells(*args[:2]),
            photo_urls=get_photos(*args[:3]), graph_png=graph_build(*args)
        )

    def GetImages(self, request, context):
        return pb.ImagesResponse(photo_urls=get_photos(request.make, request.model, request.year))


def serve():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=4), maximum_concurrent_rpcs=32)
    rpc.add_PredictionServiceServicer_to_server(PredictionService(), server)
    health_pb2_grpc.add_HealthServicer_to_server(health.HealthServicer(), server)
    server.add_insecure_port("[::]:50051")
    server.start()
    logging.info("Prediction server listening on 50051")
    for sig in (signal.SIGINT, signal.SIGTERM):
        signal.signal(sig, lambda *_: server.stop(5))
    server.wait_for_termination()


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    serve()

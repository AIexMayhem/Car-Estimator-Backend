import unittest
from concurrent.futures import ThreadPoolExecutor
from predictor.analyze import get_car_info, graph_build


class InferenceTest(unittest.TestCase):
    args = ("Toyota", "Camry", 2015, 180, "Sedan", 2022, 85000, "Black")

    def test_reference(self):
        self.assertEqual(get_car_info(*self.args), 4724)

    def test_unknown_make(self):
        with self.assertRaises(ValueError):
            get_car_info("unknown", *self.args[1:])

    def test_concurrent_graphs(self):
        with ThreadPoolExecutor(4) as pool:
            images = list(pool.map(lambda _: graph_build(*self.args), range(8)))
        self.assertTrue(images[0].startswith(b"\x89PNG"))
        self.assertEqual(len(set(images)), 1)

    def test_nonpositive_estimate_is_not_published(self):
        import grpc
        import prediction_pb2 as pb
        from server import PredictionService

        class Context:
            def abort(self, code, details):
                raise RuntimeError(code)

        request = pb.PredictRequest(make="Toyota", model="Camry", year=2015,
            hp=100, body="Sedan", yearsell=2023, odometer=200000, color="Black")
        with self.assertRaises(RuntimeError) as caught:
            PredictionService().Predict(request, Context())
        self.assertEqual(caught.exception.args[0], grpc.StatusCode.OUT_OF_RANGE)

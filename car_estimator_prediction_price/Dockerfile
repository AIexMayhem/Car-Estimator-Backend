FROM python:3.12-slim
WORKDIR /app
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
COPY car_estimator_prediction_price/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY car_estimator_prediction_price/*.py ./
COPY car_estimator_prediction_price/predictor/ predictor/
USER 65532:65532
CMD ["python", "server.py"]

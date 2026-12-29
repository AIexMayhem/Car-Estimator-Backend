.PHONY: init up down check test-go test-python smoke integration
PYTHON ?= python3
init:
	sh scripts/init-env.sh
up:
	docker compose up --wait --build --wait-timeout 180
down:
	docker compose down
check: test-go test-python
	docker compose config -q
test-go:
	@set -e; for dir in car_estimator_api_contracts car_estimator_authorization car_estimator_api_gateway car_estimator_feed; do \
		(cd $$dir && go mod verify && go vet ./... && go test -count=1 -race -cover ./... && go build ./...); done
test-python:
	cd car_estimator_prediction_price && $(PYTHON) -m unittest discover -s tests -v
smoke:
	$(PYTHON) scripts/smoke.py
integration:
	cd car_estimator_authorization && go test -race -count=1 -tags=integration ./tests/integration

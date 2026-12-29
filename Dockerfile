FROM golang:1.26-alpine AS build
ARG SERVICE
WORKDIR /src
COPY car_estimator_api_contracts/ car_estimator_api_contracts/
COPY car_estimator_${SERVICE}/go.mod car_estimator_${SERVICE}/go.sum service/
WORKDIR /src/service
RUN go mod download
COPY car_estimator_${SERVICE}/ ./
RUN mkdir -p database/migrations && CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /server .

FROM alpine:3.23
WORKDIR /app
COPY --from=build /server /app/server
COPY --from=build /src/service/database/migrations ./database/migrations
USER 65532:65532
ENTRYPOINT ["/app/server"]

FROM golang:1.24 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/order_service ./cmd/

FROM gcr.io/distroless/base-debian12
COPY --from=build /bin/order_service /bin/order_service
COPY config/config.yaml /config/config.yaml
EXPOSE 8081
ENTRYPOINT ["/bin/order_service"]
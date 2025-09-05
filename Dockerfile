FROM golang:1.24 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/order_service ./cmd/
RUN CGO_ENABLED=0 go build -o /bin/migrator ./cmd/migrate

FROM gcr.io/distroless/base-debian12
COPY --from=build /bin/order_service /bin/order_service
COPY --from=build /bin/migrator /bin/migrator
COPY config/config.yaml /config/config.yaml
COPY migrations /migrations
EXPOSE 8081
CMD ["/bin/order_service"]
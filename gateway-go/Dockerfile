FROM golang:1.22-bookworm AS build
WORKDIR /src/gateway-go
COPY gateway-go/go.mod ./
COPY gateway-go ./
RUN go build -o /out/gateway ./cmd/gateway

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=build /out/gateway /usr/local/bin/gateway
EXPOSE 8443
CMD ["gateway"]


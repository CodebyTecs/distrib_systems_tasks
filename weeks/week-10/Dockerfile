FROM golang:1.25.5 AS builder
WORKDIR /src/app

COPY app/go.mod app/go.sum ./
RUN go mod download

COPY app/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o week10 ./cmd/shipments-service

FROM scratch
WORKDIR /app

COPY --from=builder /src/app/week10 ./week10

EXPOSE 8287
ENTRYPOINT ["./week10"]

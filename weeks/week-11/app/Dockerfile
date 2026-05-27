FROM golang:1.25.5 AS builder

WORKDIR /app

COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o shipments-service ./cmd/shipments-service

FROM alpine:3.18

WORKDIR /app

COPY --from=builder /app/shipments-service /app/shipments-service

EXPOSE 8238

CMD ["/app/shipments-service"]

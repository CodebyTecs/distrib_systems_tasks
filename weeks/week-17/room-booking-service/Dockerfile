FROM alpine:3.20
WORKDIR /app
COPY bin/booking-service ./booking-service
COPY bin/notification-service ./notification-service

EXPOSE 8152
CMD ["./booking-service"]

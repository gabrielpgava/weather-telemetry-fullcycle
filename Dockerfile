FROM golang:latest AS builder

WORKDIR /app
COPY . .

ARG SERVICE=service-b
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o weather_app ./cmd/${SERVICE}

FROM scratch
WORKDIR /app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/weather_app .
ENTRYPOINT [ "./weather_app" ]

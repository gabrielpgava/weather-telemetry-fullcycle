package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/gabrielpgava/weather-telemetry-fullcycle/internal/input"
	localTelemetry "github.com/gabrielpgava/weather-telemetry-fullcycle/internal/telemetry"
	wheather "github.com/gabrielpgava/weather-telemetry-fullcycle/internal/weather"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("warning: .env file not found, using environment variables")
	}

	otelEnabled := os.Getenv("SERVICE_A_OTEL") == "true"
	otelServiceName := os.Getenv("SERVICE_A_OTEL_SERVICE_NAME")

	serviceBURL := os.Getenv("SERVICE_B_URL")
	if serviceBURL == "" {
		serviceBURL = "http://localhost:8081/weather"
	}

	var otelShutdown func(context.Context) error
	if otelEnabled {
		otelShutdown, err = localTelemetry.InitTracer(context.Background(), otelServiceName)
		if err != nil {
			log.Fatalf("Failed to set up OpenTelemetry: %v", err)
		}
		defer func() {
			err = errors.Join(err, otelShutdown(context.Background()))
		}()

		http.DefaultTransport = otelhttp.NewTransport(http.DefaultTransport)
	}

	httpClient := &http.Client{}
	repository := wheather.NewWeatherRepository(httpClient)
	cepResolver := wheather.NewCEPResolver(repository)
	inputHandler := input.NewHandler(httpClient, serviceBURL, cepResolver)

	port := os.Getenv("SERVICE_A_PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.Handle("/weather", inputHandler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to Service A. Use POST /weather with {\"cep\":\"29902555\"}"))
	})

	var handler http.Handler = mux
	if otelEnabled {
		handler = otelhttp.NewHandler(mux, "service-a")
	}

	addr := ":" + port
	log.Printf("Starting Service A on %s", addr)

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("Service A failed to start: %v", err)
	}
}

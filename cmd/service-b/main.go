package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"

	localTelemetry "github.com/gabrielpgava/weather-telemetry-fullcycle/internal/telemetry"
	weather "github.com/gabrielpgava/weather-telemetry-fullcycle/internal/weather"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("warning: .env file not found, using environment variables")
	}

	otelEnabled := os.Getenv("SERVICE_B_OTEL") == "true"
	otelServiceName := os.Getenv("SERVICE_B_OTEL_SERVICE_NAME")

	var otelShutdown func(context.Context) error
	if otelEnabled {
		// Set up OpenTelemetry.
		otelShutdown, err = localTelemetry.SetupOTelSDK(context.Background(), otelServiceName)
		if err != nil {
			log.Fatalf("Failed to set up OpenTelemetry: %v", err)
		}
		// Handle shutdown properly so nothing leaks.
		defer func() {
			err = errors.Join(err, otelShutdown(context.Background()))
		}()
	}

	httpClient := &http.Client{}
	repository := weather.NewWeatherRepository(httpClient)
	weatherService := weather.NewWeatherUseCase(repository)

	inputHandler := weather.NewWeatherHandler(weatherService)

	mux := http.NewServeMux()
	mux.Handle("/weather", inputHandler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to Service B. Use POST /weather with {\"city\":\"Sao Paulo\"}"))
	})

	var handler http.Handler = mux
	if otelEnabled {
		handler = otelhttp.NewHandler(mux, "/")
	}

	port := os.Getenv("SERVICE_B_PORT")
	if port == "" {
		port = "8081"
	}

	addr := ":" + port
	log.Printf("Starting Service B on %s", addr)

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("Service B failed to start: %v", err)
	}
}

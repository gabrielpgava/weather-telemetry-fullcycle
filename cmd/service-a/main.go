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

	serviceBURL := os.Getenv("SERVICE_B_URL")
	if serviceBURL == "" {
		serviceBURL = "http://localhost:8081/weather"
	}

	// Set up OpenTelemetry.
	otelShutdown, err := localTelemetry.SetupOTelSDK(context.Background())
	if err != nil {
		log.Fatalf("Failed to set up OpenTelemetry: %v", err)
	}
	// Handle shutdown properly so nothing leaks.
	defer func() {
		err = errors.Join(err, otelShutdown(context.Background()))
	}()

	httpClient := &http.Client{}
	repository := wheather.NewWeatherRepository(httpClient)
	cepResolver := wheather.NewCEPResolver(repository)
	handler := input.NewHandler(httpClient, serviceBURL, cepResolver)

	http.Handle("/weather", handler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to Service A. Use POST /weather with {\"cep\":\"29902555\"}"))
	})

	port := os.Getenv("SERVICE_A_PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.Handle("/weather", handler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to Service A. Use POST /weather with {\"cep\":\"29902555\"}"))
	})

	otelHandler := otelhttp.NewHandler(mux, "/")

	addr := ":" + port
	log.Printf("Starting Service A on %s", addr)

	if err := http.ListenAndServe(addr, otelHandler); err != nil {
		log.Fatalf("Service A failed to start: %v", err)
	}
}

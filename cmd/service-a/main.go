package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gabrielpgava/cloudrun-weather-fullcycle/internal/input"
	wheather "github.com/gabrielpgava/cloudrun-weather-fullcycle/internal/weather"
	"github.com/joho/godotenv"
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

	addr := ":" + port
	log.Printf("Starting Service A on %s", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Service A failed to start: %v", err)
	}
}

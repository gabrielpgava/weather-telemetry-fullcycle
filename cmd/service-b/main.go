package main

import (
	"log"
	"net/http"
	"os"

	weather "github.com/gabrielpgava/cloudrun-weather-fullcycle/internal/weather"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("warning: .env file not found, using environment variables")
	}

	httpClient := &http.Client{}
	repository := weather.NewWeatherRepository(httpClient)
	weatherService := weather.NewWeatherUseCase(repository)

	handler := weather.NewWeatherHandler(weatherService)
	http.Handle("/weather", handler)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to Service B. Use POST /weather with {\"city\":\"Sao Paulo\"}"))
	})

	port := os.Getenv("SERVICE_B_PORT")
	if port == "" {
		port = "8081"
	}

	addr := ":" + port
	log.Printf("Starting Service B on %s", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Service B failed to start: %v", err)
	}
}

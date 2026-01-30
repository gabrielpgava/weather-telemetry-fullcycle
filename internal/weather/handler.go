package wheather

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gabrielpgava/weather-telemetry-fullcycle/internal/city"
)

type weatherHandler struct {
	weatherService WeatherService
}

func NewWeatherHandler(weatherService WeatherService) *weatherHandler {
	return &weatherHandler{
		weatherService: weatherService,
	}
}

func (h *weatherHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"message": "method not allowed"})
		return
	}

	cityName, err := city.ParseCity(r.Body)
	if err != nil {
		fmt.Println("Invalid city:", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{"message": "invalid city"})
		return
	}

	weatherData, err := h.weatherService.GetWeather(cityName)
	if err != nil {
		fmt.Println("Error fetching weather data:", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "error fetching weather data"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(weatherData)
}

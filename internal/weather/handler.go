package wheather

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gabrielpgava/cloudrun-weather-fullcycle/internal/zipcode"
)

type weatherHandler struct {
	weatherService WeatherService
	cepResolver    CEPResolver
}

func NewWeatherHandler(weatherService WeatherService, cepResolver CEPResolver) *weatherHandler {
	return &weatherHandler{
		weatherService: weatherService,
		cepResolver:    cepResolver,
	}
}

func (h *weatherHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"message": "method not allowed"})
		return
	}

	cep, err := zipcode.ParseCEP(r.Body)
	if err != nil {
		fmt.Println("Invalid CEP:", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{"message": "invalid zipcode"})
		return
	}

	cityName, err := h.cepResolver.GetCityByCep(cep)
	if err != nil {
		fmt.Println("Error resolving CEP:", err)
		w.Header().Set("Content-Type", "application/json")
		if errors.Is(err, ErrCepNotFound) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"message": "can not find zipcode"})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "error resolving zipcode"})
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

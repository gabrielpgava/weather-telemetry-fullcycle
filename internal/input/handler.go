package input

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	wheather "github.com/gabrielpgava/weather-telemetry-fullcycle/internal/weather"
	"github.com/gabrielpgava/weather-telemetry-fullcycle/internal/zipcode"
)

type Handler struct {
	client      *http.Client
	serviceBURL string
	cepResolver wheather.CEPResolver
}

func NewHandler(client *http.Client, serviceBURL string, cepResolver wheather.CEPResolver) *Handler {
	return &Handler{
		client:      client,
		serviceBURL: serviceBURL,
		cepResolver: cepResolver,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"message": "method not allowed"})
		return
	}

	cep, err := zipcode.ParseCEP(r.Body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{"message": "invalid zipcode"})
		return
	}

	cityName, err := h.cepResolver.GetCityByCep(cep)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		if errors.Is(err, wheather.ErrCepNotFound) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"message": "can not find zipcode"})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "error resolving zipcode"})
		return
	}

	payload, err := json.Marshal(map[string]string{"city": cityName})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "error encoding request"})
		return
	}

	req, err := http.NewRequest(http.MethodPost, h.serviceBURL, bytes.NewReader(payload))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "error creating request"})
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.client.Do(req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"message": "error contacting service b"})
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, resp.Body); err != nil {
		fmt.Println("Error copying response:", err)
	}
}

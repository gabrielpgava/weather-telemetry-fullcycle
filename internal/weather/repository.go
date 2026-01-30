package wheather

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var ErrCepNotFound = errors.New("can not find zipcode")

type weatherRepository struct {
	httpClient *http.Client
	weatherURL string
	cepURL     string
	apiKey     string
}

func NewWeatherRepository(httpClient *http.Client) *weatherRepository {
	return &weatherRepository{
		httpClient: httpClient,
		weatherURL: "http://api.weatherapi.com/v1/current.json",
		cepURL:     "https://viacep.com.br/ws",
		apiKey:     os.Getenv("WHEATHERKEY"),
	}
}

func (w *weatherRepository) GetWeatherData(city string) (WheatherData, error) {
	if w.apiKey == "" {
		return WheatherData{}, fmt.Errorf("WHEATHERKEY environment variable not set")
	}

	formattedCity := formatCityName(city)
	url := fmt.Sprintf("%s?key=%s&q=%s&aqi=no", w.weatherURL, w.apiKey, formattedCity)
	resp, err := w.httpClient.Get(url)
	if err != nil {
		return WheatherData{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return WheatherData{}, fmt.Errorf("weather api returned status %d", resp.StatusCode)
	}

	var body map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		return WheatherData{}, err
	}

	current, ok := body["current"].(map[string]interface{})
	if !ok {
		return WheatherData{}, fmt.Errorf("weather api response missing current")
	}
	tempC, ok := current["temp_c"].(float64)
	if !ok {
		return WheatherData{}, fmt.Errorf("weather api response missing temp_c")
	}
	return WheatherData{
		CityName: city,
		Temp_C:   tempC,
	}, nil
}

func (w *weatherRepository) GetCityByCep(cep string) (string, error) {
	url := fmt.Sprintf("%s/%s/json/", w.cepURL, cep)
	resp, err := w.httpClient.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("cep api returned status %d", resp.StatusCode)
	}

	var body map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		return "", err
	}

	if erroVal, ok := body["erro"].(bool); ok && erroVal {
		return "", ErrCepNotFound
	}

	cityRaw, ok := body["localidade"].(string)
	if !ok || cityRaw == "" {
		return "", ErrCepNotFound
	}

	return cityRaw, nil
}

func formatCityName(s string) string {
	t := norm.NFD.String(strings.ToLower(strings.TrimSpace(s)))
	t = strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r):
			return -1
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return r
		case unicode.IsSpace(r) || r == '-' || r == '_':
			return ' '
		default:
			return -1
		}
	}, t)

	return strings.Join(strings.Fields(t), "-")
}

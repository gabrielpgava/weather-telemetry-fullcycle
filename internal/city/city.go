package city

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
)

var ErrInvalidCity = errors.New("invalid city")

type cityPayload struct {
	City interface{} `json:"city"`
}

func ParseCity(body io.Reader) (string, error) {
	if body == nil {
		return "", ErrInvalidCity
	}

	var payload cityPayload
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&payload); err != nil {
		return "", ErrInvalidCity
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return "", ErrInvalidCity
	}

	cityStr, ok := payload.City.(string)
	if !ok {
		return "", ErrInvalidCity
	}
	cityStr = strings.TrimSpace(cityStr)
	if cityStr == "" {
		return "", ErrInvalidCity
	}

	return cityStr, nil
}

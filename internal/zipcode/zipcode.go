package zipcode

import (
	"encoding/json"
	"errors"
	"io"
	"unicode"
)

var ErrInvalidZipcode = errors.New("invalid zipcode")

type cepPayload struct {
	Cep interface{} `json:"cep"`
}

func ParseCEP(body io.Reader) (string, error) {
	if body == nil {
		return "", ErrInvalidZipcode
	}

	var payload cepPayload
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&payload); err != nil {
		return "", ErrInvalidZipcode
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return "", ErrInvalidZipcode
	}

	cepStr, ok := payload.Cep.(string)
	if !ok {
		return "", ErrInvalidZipcode
	}
	if !IsValid(cepStr) {
		return "", ErrInvalidZipcode
	}

	return cepStr, nil
}

func IsValid(cep string) bool {
	if len(cep) != 8 {
		return false
	}
	for _, r := range cep {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/domain/entity"
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/shared"
	weatherUC "github.com/DSanches92/fullcycle-deploy-cloud-run/internal/usecase/weather"
)

type MockViaCEPClient struct {
	location string
	err      error
}

func (m *MockViaCEPClient) GetLocationByZipcode(zipcode entity.Zipcode) (string, error) {
	return m.location, m.err
}

type MockWeatherClient struct {
	tempC float64
	err   error
}

func (m *MockWeatherClient) GetTemperature(city string) (float64, error) {
	return m.tempC, m.err
}

func setupHandler(viacep *MockViaCEPClient, weatherClient *MockWeatherClient) *WeatherHandler {
	converter := shared.NewConverter()
	uc := weatherUC.NewGetWeatherUseCase(viacep, weatherClient, converter)
	return NewWeatherHandler(uc)
}

func TestHandleWeather_InvalidZipcode(t *testing.T) {
	viacep := &MockViaCEPClient{}
	weatherClient := &MockWeatherClient{}
	h := setupHandler(viacep, weatherClient)

	tests := []struct {
		name     string
		zipcode  string
		expected int
		message  string
	}{
		{"too short", "123", http.StatusUnprocessableEntity, "invalid zipcode"},
		{"with letters", "1234567A", http.StatusUnprocessableEntity, "invalid zipcode"},
		{"empty", "", http.StatusUnprocessableEntity, "invalid zipcode"},
		{"special chars", "12345!78", http.StatusUnprocessableEntity, "invalid zipcode"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/"+tt.zipcode, nil)
			req.SetPathValue("zipcode", tt.zipcode)
			rr := httptest.NewRecorder()

			h.HandleWeather(rr, req)

			if rr.Code != tt.expected {
				t.Errorf("status code = %d, want %d", rr.Code, tt.expected)
			}

			var resp ErrorResponse
			if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if resp.Message != tt.message {
				t.Errorf("message = %s, want %s", resp.Message, tt.message)
			}
		})
	}
}

func TestHandleWeather_ZipcodeNotFound(t *testing.T) {
	viacep := &MockViaCEPClient{
		location: "",
		err:      entity.ErrZipcodeNotFound,
	}
	weatherClient := &MockWeatherClient{}
	h := setupHandler(viacep, weatherClient)

	req := httptest.NewRequest(http.MethodGet, "/00000000", nil)
	req.SetPathValue("zipcode", "00000000")
	rr := httptest.NewRecorder()

	h.HandleWeather(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("status code = %d, want %d", rr.Code, http.StatusNotFound)
	}

	var resp ErrorResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Message != "can not find zipcode" {
		t.Errorf("message = %s, want 'can not find zipcode'", resp.Message)
	}
}

func TestHandleWeather_WeatherAPIError(t *testing.T) {
	viacep := &MockViaCEPClient{
		location: "Sao Paulo",
		err:      nil,
	}
	weatherClient := &MockWeatherClient{
		tempC: 0,
		err:   errors.New("api error"),
	}
	h := setupHandler(viacep, weatherClient)

	req := httptest.NewRequest(http.MethodGet, "/01001000", nil)
	req.SetPathValue("zipcode", "01001000")
	rr := httptest.NewRecorder()

	h.HandleWeather(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("status code = %d, want %d", rr.Code, http.StatusInternalServerError)
	}
}

func TestHandleWeather_Success(t *testing.T) {
	viacep := &MockViaCEPClient{
		location: "Sao Paulo",
		err:      nil,
	}
	weatherClient := &MockWeatherClient{
		tempC: 28.5,
		err:   nil,
	}
	h := setupHandler(viacep, weatherClient)

	req := httptest.NewRequest(http.MethodGet, "/01001000", nil)
	req.SetPathValue("zipcode", "01001000")
	rr := httptest.NewRecorder()

	h.HandleWeather(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code = %d, want %d", rr.Code, http.StatusOK)
	}

	var resp entity.Weather
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.TempC != 28.5 {
		t.Errorf("TempC = %v, want 28.5", resp.TempC)
	}
	if resp.TempF != 83.3 {
		t.Errorf("TempF = %v, want 83.3", resp.TempF)
	}
	if resp.TempK != 301.5 {
		t.Errorf("TempK = %v, want 301.5", resp.TempK)
	}
}

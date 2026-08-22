package weather

import (
	"errors"
	"testing"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/domain/entity"
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/shared"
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

func TestGetWeatherUseCase_InvalidZipcode(t *testing.T) {
	viacep := &MockViaCEPClient{}
	weather := &MockWeatherClient{}
	converter := shared.NewConverter()

	uc := NewGetWeatherUseCase(viacep, weather, converter)

	tests := []struct {
		name    string
		zipcode entity.Zipcode
	}{
		{"too short", "123"},
		{"with letters", "1234567A"},
		{"empty", ""},
		{"special chars", "12345!78"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := uc.Execute(tt.zipcode)
			if err != entity.ErrInvalidZipcode {
				t.Errorf("expected ErrInvalidZipcode, got %v", err)
			}
		})
	}
}

func TestGetWeatherUseCase_ZipcodeNotFound(t *testing.T) {
	viacep := &MockViaCEPClient{
		location: "",
		err:      entity.ErrZipcodeNotFound,
	}
	weather := &MockWeatherClient{}
	converter := shared.NewConverter()

	uc := NewGetWeatherUseCase(viacep, weather, converter)

	_, err := uc.Execute("00000000")
	if err != entity.ErrZipcodeNotFound {
		t.Errorf("expected ErrZipcodeNotFound, got %v", err)
	}
}

func TestGetWeatherUseCase_WeatherAPIError(t *testing.T) {
	viacep := &MockViaCEPClient{
		location: "Sao Paulo",
		err:      nil,
	}
	weather := &MockWeatherClient{
		tempC: 0,
		err:   errors.New("api error"),
	}
	converter := shared.NewConverter()

	uc := NewGetWeatherUseCase(viacep, weather, converter)

	_, err := uc.Execute("01001000")
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestGetWeatherUseCase_Success(t *testing.T) {
	viacep := &MockViaCEPClient{
		location: "Sao Paulo",
		err:      nil,
	}
	weather := &MockWeatherClient{
		tempC: 28.5,
		err:   nil,
	}
	converter := shared.NewConverter()

	uc := NewGetWeatherUseCase(viacep, weather, converter)

	result, err := uc.Execute("01001000")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result.TempC != 28.5 {
		t.Errorf("TempC = %v, want 28.5", result.TempC)
	}
	if result.TempF != 83.3 {
		t.Errorf("TempF = %v, want 83.3", result.TempF)
	}
	if result.TempK != 301.5 {
		t.Errorf("TempK = %v, want 301.5", result.TempK)
	}
}

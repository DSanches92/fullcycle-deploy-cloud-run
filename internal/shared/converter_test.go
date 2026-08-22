package shared

import (
	"testing"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/domain/entity"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	c := NewConverter()

	tests := []struct {
		name     string
		input    float64
		expected float64
	}{
		{"zero degrees", 0, 32},
		{" boiling point", 100, 212},
		{"negative temperature", -40, -40},
		{"body temperature", 37, 98.6},
		{"room temperature", 25, 77},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.CelsiusToFahrenheit(tt.input)
			if result != tt.expected {
				t.Errorf("CelsiusToFahrenheit(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestCelsiusToKelvin(t *testing.T) {
	c := NewConverter()

	tests := []struct {
		name     string
		input    float64
		expected float64
	}{
		{"absolute zero", 0, 273},
		{"body temperature", 37, 310},
		{"boiling point", 100, 373},
		{"negative celsius", -273, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.CelsiusToKelvin(tt.input)
			if result != tt.expected {
				t.Errorf("CelsiusToKelvin(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestConvertAll(t *testing.T) {
	c := NewConverter()

	tests := []struct {
		name     string
		input    float64
		expected entity.Weather
	}{
		{
			name:  "28.5 celsius",
			input: 28.5,
			expected: entity.Weather{
				TempC: 28.5,
				TempF: 83.3,
				TempK: 301.5,
			},
		},
		{
			name:  "zero degrees",
			input: 0,
			expected: entity.Weather{
				TempC: 0,
				TempF: 32,
				TempK: 273,
			},
		},
		{
			name:  "100 celsius",
			input: 100,
			expected: entity.Weather{
				TempC: 100,
				TempF: 212,
				TempK: 373,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.ConvertAll(tt.input)
			if result.TempC != tt.expected.TempC {
				t.Errorf("TempC = %v, want %v", result.TempC, tt.expected.TempC)
			}
			if result.TempF != tt.expected.TempF {
				t.Errorf("TempF = %v, want %v", result.TempF, tt.expected.TempF)
			}
			if result.TempK != tt.expected.TempK {
				t.Errorf("TempK = %v, want %v", result.TempK, tt.expected.TempK)
			}
		})
	}
}

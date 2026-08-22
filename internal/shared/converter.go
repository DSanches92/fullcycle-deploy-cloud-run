package shared

import (
	"math"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/domain/entity"
)

type Converter struct{}

func NewConverter() *Converter {
	return &Converter{}
}

func roundTo1Decimal(value float64) float64 {
	return math.Round(value*10) / 10
}

func (c *Converter) CelsiusToFahrenheit(tempC float64) float64 {
	return roundTo1Decimal(tempC*1.8 + 32)
}

func (c *Converter) CelsiusToKelvin(tempC float64) float64 {
	return roundTo1Decimal(tempC + 273)
}

func (c *Converter) ConvertAll(tempC float64) entity.Weather {
	return entity.Weather{
		TempC: tempC,
		TempF: c.CelsiusToFahrenheit(tempC),
		TempK: c.CelsiusToKelvin(tempC),
	}
}

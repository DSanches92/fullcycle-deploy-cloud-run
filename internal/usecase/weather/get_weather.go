package weather

import (
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/domain/entity"
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/shared"
)

type ViaCEPClient interface {
	GetLocationByZipcode(zipcode entity.Zipcode) (string, error)
}

type WeatherClient interface {
	GetTemperature(city string) (float64, error)
}

type GetWeatherUseCase struct {
	viacepClient  ViaCEPClient
	weatherClient WeatherClient
	converter     *shared.Converter
}

func NewGetWeatherUseCase(viacepClient ViaCEPClient, weatherClient WeatherClient, converter *shared.Converter) *GetWeatherUseCase {
	return &GetWeatherUseCase{
		viacepClient:  viacepClient,
		weatherClient: weatherClient,
		converter:     converter,
	}
}

func (uc *GetWeatherUseCase) Execute(zipcode entity.Zipcode) (entity.Weather, error) {
	if err := zipcode.Validate(); err != nil {
		return entity.Weather{}, err
	}

	city, err := uc.viacepClient.GetLocationByZipcode(zipcode)
	if err != nil {
		return entity.Weather{}, err
	}

	tempC, err := uc.weatherClient.GetTemperature(city)
	if err != nil {
		return entity.Weather{}, err
	}

	weather := uc.converter.ConvertAll(tempC)
	return weather, nil
}

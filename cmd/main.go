package main

import (
	"log"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/infra/client"
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/infra/web"
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/infra/web/handler"
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/shared"
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/usecase/weather"
)

func main() {
	env, err := shared.NewEnv()
	if err != nil {
		log.Fatal(err)
	}

	converter := shared.NewConverter()

	viacepClient := client.NewViaCEPClient()
	weatherClient := client.NewWeatherAPIClient(env.WeatherAPIKey)

	getWeatherUC := weather.NewGetWeatherUseCase(viacepClient, weatherClient, converter)
	weatherHandler := handler.NewWeatherHandler(getWeatherUC)

	router := web.NewRouter(weatherHandler)
	server := web.NewServer(":"+env.Port, router)
	server.Start()
}

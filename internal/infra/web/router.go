package web

import (
	"net/http"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/infra/web/handler"
)

func NewRouter(weatherHandler *handler.WeatherHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{zipcode}", weatherHandler.HandleWeather)
	return mux
}

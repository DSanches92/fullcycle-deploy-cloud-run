package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/domain/entity"
	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/usecase/weather"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

type WeatherHandler struct {
	getWeatherUC *weather.GetWeatherUseCase
}

func NewWeatherHandler(getWeatherUC *weather.GetWeatherUseCase) *WeatherHandler {
	return &WeatherHandler{
		getWeatherUC: getWeatherUC,
	}
}

func (h *WeatherHandler) HandleWeather(w http.ResponseWriter, r *http.Request) {
	zipcode := entity.Zipcode(r.PathValue("zipcode"))

	result, err := h.getWeatherUC.Execute(zipcode)
	if err != nil {
		h.handleError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func (h *WeatherHandler) handleError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	switch {
	case errors.Is(err, entity.ErrInvalidZipcode):
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "invalid zipcode"})
	case errors.Is(err, entity.ErrZipcodeNotFound):
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "can not find zipcode"})
	default:
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "internal server error"})
	}
}

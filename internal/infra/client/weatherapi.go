package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type WeatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
	Error struct {
		Code int    `json:"code"`
		Msg  string `json:"message"`
	} `json:"error"`
}

type WeatherAPIClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewWeatherAPIClient(apiKey string) *WeatherAPIClient {
	return &WeatherAPIClient{
		apiKey:  apiKey,
		baseURL: "https://api.weatherapi.com/v1",
		client:  &http.Client{},
	}
}

func (w *WeatherAPIClient) GetTemperature(city string) (float64, error) {
	url := fmt.Sprintf("%s/current.json?key=%s&q=%s", w.baseURL, w.apiKey, url.QueryEscape(city))

	resp, err := w.client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	var weatherResp WeatherAPIResponse
	if err := json.Unmarshal(body, &weatherResp); err != nil {
		return 0, err
	}

	if weatherResp.Error.Code != 0 {
		return 0, fmt.Errorf("weatherapi error: %s", weatherResp.Error.Msg)
	}

	return weatherResp.Current.TempC, nil
}

package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestWeatherAPIClient(server *httptest.Server, apiKey string) *WeatherAPIClient {
	return &WeatherAPIClient{
		apiKey:  apiKey,
		baseURL: server.URL,
		client:  server.Client(),
	}
}

func TestWeatherAPIClient_Success(t *testing.T) {
	var requestedPath, requestedQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		requestedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"current": {"temp_c": 28.5}}`))
	}))
	defer server.Close()

	client := newTestWeatherAPIClient(server, "test-key")
	tempC, err := client.GetTemperature("Sao Paulo")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tempC != 28.5 {
		t.Errorf("tempC = %v, want 28.5", tempC)
	}
	if requestedPath != "/current.json" {
		t.Errorf("request path = %q, want %q", requestedPath, "/current.json")
	}
	if !strings.Contains(requestedQuery, "key=test-key") {
		t.Errorf("query = %q, expected api key param", requestedQuery)
	}
	if !strings.Contains(requestedQuery, "q=Sao+Paulo") {
		t.Errorf("query = %q, expected encoded city param", requestedQuery)
	}
}

func TestWeatherAPIClient_EncodesSpecialCharacters(t *testing.T) {
	var requestedQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedQuery = r.URL.RawQuery
		w.Write([]byte(`{"current": {"temp_c": 20}}`))
	}))
	defer server.Close()

	client := newTestWeatherAPIClient(server, "test-key")
	_, err := client.GetTemperature("São Paulo")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(requestedQuery, " ") {
		t.Errorf("query = %q, contains unencoded space", requestedQuery)
	}
}

func TestWeatherAPIClient_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"error": {"code": 1006, "message": "No matching location found"}}`))
	}))
	defer server.Close()

	client := newTestWeatherAPIClient(server, "test-key")
	tempC, err := client.GetTemperature("Unknown City")

	if tempC != 0 {
		t.Errorf("expected 0 tempC on error, got %v", tempC)
	}
	if err == nil {
		t.Fatal("expected error for api error response, got nil")
	}
	if !strings.Contains(err.Error(), "No matching location found") {
		t.Errorf("error = %v, expected api message inside", err)
	}
}

func TestWeatherAPIClient_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not a json`))
	}))
	defer server.Close()

	client := newTestWeatherAPIClient(server, "test-key")
	_, err := client.GetTemperature("Sao Paulo")

	if err == nil {
		t.Fatal("expected error for invalid json, got nil")
	}
}

func TestWeatherAPIClient_UnreachableServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.Close()

	client := newTestWeatherAPIClient(server, "test-key")
	_, err := client.GetTemperature("Sao Paulo")

	if err == nil {
		t.Fatal("expected error for unreachable server, got nil")
	}
}

func TestNewWeatherAPIClient(t *testing.T) {
	client := NewWeatherAPIClient("my-key")

	if client.baseURL != "https://api.weatherapi.com/v1" {
		t.Errorf("baseURL = %q, want default", client.baseURL)
	}
	if client.apiKey != "my-key" {
		t.Errorf("apiKey = %q, want %q", client.apiKey, "my-key")
	}
	if client.client == nil {
		t.Error("expected non-nil http client")
	}
}

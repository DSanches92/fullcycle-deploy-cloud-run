package client

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/domain/entity"
)

func newTestViaCEPClient(server *httptest.Server) *ViaCEPClient {
	return &ViaCEPClient{
		baseURL: server.URL,
		client:  server.Client(),
	}
}

func TestViaCEPClient_Success(t *testing.T) {
	var requestedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"cep": "01001-000", "localidade": "Sao Paulo", "uf": "SP"}`))
	}))
	defer server.Close()

	client := newTestViaCEPClient(server)
	city, err := client.GetLocationByZipcode("01001000")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if city != "Sao Paulo" {
		t.Errorf("city = %q, want %q", city, "Sao Paulo")
	}
	if requestedPath != "/01001000/json/" {
		t.Errorf("request path = %q, want %q", requestedPath, "/01001000/json/")
	}
}

func TestViaCEPClient_ZipcodeNotFound(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"erro flag true", `{"erro": "true"}`},
		{"erro flag boolean", `{"erro": true}`},
		{"empty localidade", `{"localidade": ""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := newTestViaCEPClient(server)
			_, err := client.GetLocationByZipcode("00000000")

			if !errors.Is(err, entity.ErrZipcodeNotFound) {
				t.Errorf("expected ErrZipcodeNotFound, got %v", err)
			}
		})
	}
}

func TestViaCEPClient_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := newTestViaCEPClient(server)
	city, err := client.GetLocationByZipcode("01001000")

	if city != "" {
		t.Errorf("expected empty city, got %q", city)
	}
	if !errors.Is(err, entity.ErrZipcodeNotFound) {
		t.Errorf("expected ErrZipcodeNotFound on 500 response, got %v", err)
	}
}

func TestViaCEPClient_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not a json`))
	}))
	defer server.Close()

	client := newTestViaCEPClient(server)
	_, err := client.GetLocationByZipcode("01001000")

	if err == nil {
		t.Fatal("expected error for invalid json, got nil")
	}
}

func TestNewViaCEPClient(t *testing.T) {
	client := NewViaCEPClient()

	if client.baseURL != "https://viacep.com.br/ws" {
		t.Errorf("baseURL = %q, want default", client.baseURL)
	}
	if client.client == nil {
		t.Error("expected non-nil http client")
	}
}

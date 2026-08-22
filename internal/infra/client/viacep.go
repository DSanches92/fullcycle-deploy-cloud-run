package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/DSanches92/fullcycle-deploy-cloud-run/internal/domain/entity"
)

type ViaCEPResponse struct {
	Localidade string `json:"localidade"`
	Erro       any    `json:"erro"`
}

type ViaCEPClient struct {
	baseURL string
	client  *http.Client
}

func NewViaCEPClient() *ViaCEPClient {
	return &ViaCEPClient{
		baseURL: "https://viacep.com.br/ws",
		client:  &http.Client{},
	}
}

func (v *ViaCEPClient) GetLocationByZipcode(zipcode entity.Zipcode) (string, error) {
	url := fmt.Sprintf("%s/%s/json/", v.baseURL, string(zipcode))

	resp, err := v.client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", entity.ErrZipcodeNotFound
	}

	var viaCEPResp ViaCEPResponse
	if err := json.Unmarshal(body, &viaCEPResp); err != nil {
		return "", err
	}

	if fmt.Sprintf("%v", viaCEPResp.Erro) == "true" || viaCEPResp.Localidade == "" {
		return "", entity.ErrZipcodeNotFound
	}

	return viaCEPResp.Localidade, nil
}

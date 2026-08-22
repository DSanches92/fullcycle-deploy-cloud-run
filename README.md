# Clima por CEP no Google Cloud Run

*Sistema em Go com deploy no Cloud Run - Go Expert*

---

## Objetivo

Desenvolver um sistema em Go que receba um CEP, identifique a cidade correspondente e retorne o clima atual (temperatura em graus Celsius, Fahrenheit e Kelvin). O requisito final é que este sistema esteja publicado e acessível no **Google Cloud Run**.

---

## Acesso Cloud Run

- **URL:** https://clima-cep-1038379106487.us-central1.run.app

### Exemplos de uso

```bash
# Sucesso - 200 OK
curl https://clima-cep-1038379106487.us-central1.run.app/01001000

# CEP inexistente - 404 Not Found
curl https://clima-cep-1038379106487.us-central1.run.app/00000000

# Formato inválido - 422 Unprocessable Entity
curl https://clima-cep-1038379106487.us-central1.run.app/123
```

**Respostas:**

```json
// 200 OK - GET /01001000 (São Paulo)
{"temp_C":15.6,"temp_F":60.1,"temp_K":288.6}

// 404 Not Found - GET /00000000
{"message":"can not find zipcode"}

// 422 Unprocessable Entity - GET /123
{"message":"invalid zipcode"}
```

---

## Como Rodar - Localmente via Docker

### Pré-requisitos
- Docker instalado
- Chave da API WeatherAPI (obter em https://www.weatherapi.com/)

### Build e Execução

```bash
# Opção 1: Docker Compose (recomendado) - build + execução em um único comando
docker compose up --build -d

# Parar a aplicação
docker compose down

# Opção 2: Docker puro
docker build -t clima-cep .
docker run -e WEATHER_API_KEY=sua-chave-aqui -p 8080:8080 clima-cep
```

> **Nota:** O `docker-compose.yml` lê automaticamente as variáveis do arquivo `.env`
> (crie o seu a partir do `.env.example`).

### Testar a aplicação

```bash
# CEP válido (São Paulo)
curl http://localhost:8080/01001000

# CEP inválido (formato)
curl http://localhost:8080/123

# CEP inexistente
curl http://localhost:8080/00000000
```

### Rodar os testes

```bash
go test ./... -v
```

---

## Requisitos funcionais

- [x] **Entrada:** O sistema deve receber um CEP válido de 8 dígitos.
- [x] **Identificação de localização:** O sistema deve realizar a busca do CEP para encontrar o nome da localização (cidade).
- [x] **Consulta de clima:** A partir da localização, o sistema deve consultar a temperatura atual.
- [x] **Conversão:** O sistema deve retornar as temperaturas formatadas em Celsius, Fahrenheit e Kelvin.

---

## Especificações da API (contrato)

- [x] Cenário 1: Sucesso - **200 OK**
  ```JSON
  {
    "temp_C": 28.5,
    "temp_F": 83.3,
    "temp_K": 301.65
  }
  ```
- [x] Cenários de falha
  | Cenário            | Condição                                                  | Status | Mensagem             |
  |--------------------|-----------------------------------------------------------|:------:|:--------------------:|
  | Formato inválido   | CEP sem 8 dígitos ou com caracteres inválidos             | 422    | invalid zipcode      |
  | CEP não encontrado | CEP com formato correto, mas inexistente na base de dados | 404    | can not find zipcode |

---

## Fórmulas de conversão

- Celsius para Fahrenheit: *F = C × 1.8 + 32*
- Celsius para Kelvin: *K = C + 273*

---

## Dicas de APIs externas

Você pode utilizar as seguintes APIs (ou similares) para obter os dados:

- Localização: [ViaCEP](https://viacep.com.br/)
- Temperatura: [WeatherAPI](https://www.weatherapi.com/)

---

## Requisitos de infraestrutura e deploy

- [x] **Docker:** O projeto deve possuir um Dockerfile para containerização.
- [x] **Cloud Run:** A aplicação deve ser implantada no **Google Cloud Run** (pode utilizar o free tier).
- [x] **Testes:** Devem ser implementados testes automatizados que comprovem o funcionamento das conversões e das requisições.

---

## Entregável

- [x] **URL de acesso:** O endereço ativo da aplicação no Google Cloud Run (deve constar no README).
- [x] **Testes:** O projeto deve conter testes automatizados.
- [x] O arquivo `README` deve conter:
  - [x] A URL do sistema rodando no Cloud Run.
  - [x] Instruções de como rodar os testes e a aplicação localmente via Docker.

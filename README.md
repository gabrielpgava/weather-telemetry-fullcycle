# Cloud Run Weather Application

## Descrição
Este repositório contém dois serviços em Go:
- **Serviço A**: recebe o input do CEP via POST, valida e encaminha para o Serviço B.
- **Serviço B**: orquestra a consulta do CEP e retorna cidade + temperaturas.

## Formato do Request
Os requests devem ser feitos via **POST** no endpoint `/weather` com o body:
```json
{ "cep": "29902555" }
```

### Serviço A (input)
- Valida o CEP (string com 8 dígitos).
- Encaminha para o Serviço B via HTTP.
- URL padrão do Serviço B: `http://localhost:8081/weather` (configurável via `SERVICE_B_URL`).

### Serviço B (orquestração)
- Resolve o CEP para a cidade.
- Busca a temperatura e retorna Celsius, Fahrenheit e Kelvin.

## Rodando localmente
### Serviço B
```bash
go run ./cmd/service-b
```

### Serviço A
```bash
go run ./cmd/service-a
```

## Variáveis de ambiente
- `WHEATHERKEY`: chave da Weather API (Serviço B)
- `PORT`: porta do serviço (Serviço A padrão 8080, Serviço B padrão 8081)
- `SERVICE_B_URL`: URL do Serviço B (apenas Serviço A)


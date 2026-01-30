# Cloud Run Weather Application

## Descrição
Este repositório contém dois serviços em Go:
- **Serviço A**: recebe o input do CEP via POST, valida, resolve a cidade e encaminha para o Serviço B.
- **Serviço B**: recebe a cidade e retorna as temperaturas.

## Formato do Request
Os requests devem ser feitos via **POST** no endpoint `/weather`.
### Serviço A (input)
- Valida o CEP (string com 8 dígitos).
- Resolve o CEP para cidade e encaminha para o Serviço B via HTTP.
- URL padrão do Serviço B: `http://localhost:8081/weather` (configurável via `SERVICE_B_URL`).

Body esperado no Serviço A:
```json
{ "cep": "29902555" }
```

### Serviço B (orquestração)
- Recebe o nome da cidade.
- Busca a temperatura e retorna Celsius, Fahrenheit e Kelvin.

Body esperado no Serviço B:
```json
{ "city": "Sao Paulo" }
```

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
- `SERVICE_B_URL`: URL do Serviço B (apenas Serviço A)
- `SERVICE_A_PORT`: porta do Serviço A (padrão 8080)
- `SERVICE_B_PORT`: porta do Serviço B (padrão 8081)


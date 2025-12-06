# Desafio Pós Go Expert Labs Otel

## Sumário

- [Versões das ferramentas](#versões-das-ferramentas)
- [APIs utilizadas](#apis-utilizadas)
- [Variáveis de ambiente](#variáveis-de-ambiente)
- [Executando o projeto](#executando-o-projeto)
- [Ver o tracing distribuído entre o serviço A e B](#ver-o-tracing-distribuído-entre-o-serviço-a-e-b)
- [Requisitos](#requisitos)

### Versões das ferramentas

[[Sumário](#sumário)]

- Go: 1.24.3
- Docker: 29.0.3, build 511dad6
- Docker Compose: 2.40.3

### APIs utilizadas

[[Sumário](#sumário)]

- CEP: https://brasilapi.com.br/
- Clima: https://www.weatherapi.com/

### Variáveis de ambiente

[[Sumário](#sumário)]

#### Serviço A

| Nome            | Descrição                           |
| --------------- | ----------------------------------- |
| WEB_SERVER_PORT | A porta que o serviço A vai atender |
| SERVICE_B_HOST  | O endereço e porta do serviço B     |

#### Serviço B

| Nome            | Descrição                           |
| --------------- | ----------------------------------- |
| WEB_SERVER_PORT | A porta que o serviço B vai atender |
| WEATHER_API_KEY | Chave de API da API de clima        |

### Executando o projeto

[[Sumário](#sumário)]

Os comandos utilizados para operar parte do projeto estão presentes no arquivo **Makefile** na raiz do projeto. Isso foi feito para facilitar a execução de comandos extensos utilizando o **Make**. Caso não possua o **Make**, basta copiar o comando da **recipe**.

:warning: Se o comando **docker compose** não for reconhecido, substitua no arquivo **Makefile** por **docker-compose**. :warning:

Os comandos são:

```bash
# Fazer o build das imagens do serviços A e B
make build
```

```bash
# Criar e rodar os containers do projeto
make up
```

```bash
# Parar e remover os containers do projeto
make down
```

```bash
# Rodar os containers do projeto
make start
```

```bash
# Parar os containers do projeto
make stop
```

```bash
# Imprime os logs dos containers do projeto
make logs
```

Para executar o projeto é necessário:

1. Realizar o build das imagens dos serviços A e B utilizando o comando **make build**.
2. Criar no diretório do **servico-b** o arquivo **.env** com as variáveis de ambiente do [Serviço B](#serviço-b) preenchidas.
3. Executar o comando **make up**.
4. Aguardar todos os containers do projeto subirem.
5. Para ver os logs dos containers, basta executar o comando **make logs**.

O serviço A possui apenas uma rota POST em / e o CEP é informado como parâmetro do body:

POST http://localhost:8081 HTTP/1.1
Content-Type: application/json

```json
{
  "cep": "11222000"
}
```

### Ver o tracing distribuído entre o serviço A e B

[[Sumário](#sumário)]

Após realizar a requisição POST no serviço A, acesse **http://localhost:9411/** para ver a informação de tracing no Zipkin

### Requisitos

[[Sumário](#sumário)]

- [x] Implementar tracing distribuído entre Serviço A - Serviço B
- [x] Utilizar span para medir o tempo de resposta do serviço de busca de CEP e busca de temperatura

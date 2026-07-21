# Sistema de leilões

API de leilões em Go com MongoDB. Cada leilão é criado com status ativo e é
fechado automaticamente em uma Goroutine quando sua duração expira.

## Executar com Docker Compose

Requisitos: Docker e Docker Compose.

```bash
docker compose up --build
```

A API estará disponível em `http://localhost:8080` e o MongoDB em
`localhost:27017`. Para encerrar os serviços:

```bash
docker compose down
```

## Configuração

As variáveis usadas pelo Docker Compose estão em `cmd/auction/.env`:

- `AUCTION_DURATION`: duração do leilão no formato aceito por
  [`time.ParseDuration`](https://pkg.go.dev/time#ParseDuration), por exemplo
  `30s`, `5m` ou `1h`;
- `AUCTION_INTERVAL`: configuração legada, usada somente quando
  `AUCTION_DURATION` não estiver definida;
- `MONGODB_URL`: URL de conexão do MongoDB;
- `MONGODB_DB`: nome do banco de dados.

Se a duração estiver ausente, inválida ou não for positiva, o sistema usa
`5m`. A mesma duração é usada para fechar leilões e impedir novos lances após
o prazo.

## Executar localmente

Com o MongoDB disponível e as variáveis de ambiente configuradas:

```bash
MONGODB_URL='mongodb://admin:admin@localhost:27017/auctions?authSource=admin' \
  go run ./cmd/auction
```

## Testes

```bash
go test ./...
```

O teste do repositório de leilões usa o mock do driver MongoDB. Ele cria um
leilão ativo, aguarda a duração configurada e confirma que o status consultado
é `Completed`.

## Exemplo de criação

```bash
curl -X POST http://localhost:8080/auction \
  -H 'Content-Type: application/json' \
  -d '{
    "product_name": "Notebook",
    "category": "Electronics",
    "description": "A notebook in excellent condition",
    "condition": 2
  }'
```

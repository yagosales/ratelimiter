# Rate Limiter em Go

Middleware HTTP que limita requisições por IP ou por token (header `API_KEY`), com Redis.
O limite do token tem precedência sobre o do IP.

## Executar
```bash
docker compose up --build
curl -i localhost:8080
curl -i -H "API_KEY: abc123" localhost:8080
```

## Testes (somente Docker)
```bash
docker compose --profile test run --rm tests
docker compose down
```

## Configuração (.env)
| Variável | Descrição |
|---|---|
| IP_LIMIT | req/s por IP |
| TOKEN_LIMIT_DEFAULT | req/s para tokens sem limite próprio |
| TOKEN_LIMITS | limites por token, `token:limite,token2:limite2` |
| BLOCK_DURATION_SECONDS | tempo de bloqueio após exceder |
| REDIS_ADDR / REDIS_PASSWORD / REDIS_DB | conexão Redis |

## Trocar a estratégia de persistência
Implemente `storage.Storage` (`Incr`, `IsBlocked`, `Block`) em `internal/storage`
e troque `storage.NewRedis(...)` em `cmd/server/main.go`.
Há uma implementação em memória (`storage.NewMemory`) como exemplo.

## Arquitetura
- `limiter`: regra de negócio (precedência, contagem, bloqueio), sem dependência de HTTP.
- `middleware`: extrai IP e token, responde 429.
- `storage`: Strategy de persistência.
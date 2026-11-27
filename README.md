# fintech

API em **Go** (Gin + SQLite) para serviços financeiros, com configuração por variáveis de ambiente (Viper).

## Estrutura

```
cmd/api            ponto de entrada
internal/config    configuração (PORT, DATABASE_DSN)
internal/health    endpoint de saúde
internal/shared    banco de dados e middlewares
```

## Rodando

```bash
go run ./cmd/api        # porta 8080
curl localhost:8080/api/health
```

| Variável | Padrão |
|---|---|
| `PORT` | `8080` |
| `DATABASE_DSN` | `fintech.db` |

## Roadmap

Contas, lançamentos e transferências idempotentes (ver o design em [portfolio/ledger-api](https://github.com/danielandrade-dev/portfolio)).

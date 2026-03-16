# go-banking-api

API REST bancária em Go com banco de dados in-memory, seguindo Clean Architecture e SOLID.

## Funcionalidades

- **Contas (Account):** criar, listar, buscar, atualizar e remover (bloqueado se houver transações)
- **Transações:** Transfer (entre contas), Deposit (crédito avulso) e Withdraw (débito avulso)
- **Documentação Swagger** interativa em `/swagger/index.html`
- **Testes unitários** com mocks nos use cases e handlers

---

## Pré-requisitos

- [Go 1.22+](https://golang.org/dl/)
- [swag CLI](https://github.com/swaggo/swag) para gerar a documentação Swagger

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

---

## Instalação e Execução

```bash
# Clone o repositório
git clone https://github.com/go-banking-api/go-banking-api
cd go-banking-api

# Instale as dependências
go mod tidy

# Gere a documentação Swagger
swag init -g cmd/main.go --output docs

# Execute o servidor
go run cmd/main.go
```

O servidor sobe em **http://localhost:8080**

Swagger UI disponível em **http://localhost:8080/swagger/index.html**

---

## Endpoints

### Accounts

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/api/v1/accounts` | Cria uma nova conta |
| `GET` | `/api/v1/accounts` | Lista todas as contas |
| `GET` | `/api/v1/accounts/:id` | Busca conta por ID |
| `PUT` | `/api/v1/accounts/:id` | Atualiza nome e documento |
| `DELETE` | `/api/v1/accounts/:id` | Remove conta (erro se tiver transações) |

### Transactions

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/api/v1/transactions` | Cria uma transação |
| `GET` | `/api/v1/transactions/:id` | Busca transação por ID |
| `GET` | `/api/v1/transactions/account/:account_id` | Lista transações de uma conta |

---

## Exemplos de Uso

### Criar conta

```bash
curl -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{"name": "João Silva", "document": "123.456.789-00"}'
```

### Depositar

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{"to_account_id": "<ACCOUNT_ID>", "amount": 1000.00, "type": "DEPOSIT"}'
```

### Transferir

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "from_account_id": "<FROM_ID>",
    "to_account_id": "<TO_ID>",
    "amount": 250.00,
    "type": "TRANSFER"
  }'
```

### Sacar

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{"from_account_id": "<ACCOUNT_ID>", "amount": 100.00, "type": "WITHDRAW"}'
```

---

## Tipos de Transação

| Tipo | `from_account_id` | `to_account_id` | Descrição |
|---|---|---|---|
| `TRANSFER` | Obrigatório | Obrigatório | Transferência entre contas |
| `DEPOSIT` | Não enviado | Obrigatório | Depósito em uma conta |
| `WITHDRAW` | Obrigatório | Não enviado | Saque de uma conta |

---

## Testes

```bash
# Executar todos os testes com cobertura
go test ./tests/... -v -cover

# Apenas use cases
go test ./tests/usecase/... -v

# Apenas handlers
go test ./tests/handler/... -v
```

---

## Arquitetura

```
cmd/
└── main.go                        # Entrypoint e injeção de dependências

internal/
├── domain/
│   ├── entity/                    # Account, Transaction
│   ├── repository/                # Interfaces dos repositórios
│   └── errors/                    # Erros de domínio tipados
├── usecase/
│   ├── account/                   # CRUD de contas
│   └── transaction/               # Criação e leitura de transações
├── infra/repository/memory/       # Repositórios in-memory (thread-safe)
└── interface/http/
    ├── handler/                   # Handlers HTTP (Gin)
    ├── dto/                       # Request/Response DTOs
    ├── middleware/                 # Mapeamento de erros
    └── router.go                  # Configuração de rotas

tests/
├── mock/                          # Mocks de repositórios
├── usecase/                       # Testes de use cases
└── handler/                       # Testes de handlers (httptest)

docs/                              # Swagger gerado automaticamente
```

Consulte [CONTEXT.md](./CONTEXT.md) para detalhes completos de arquitetura e decisões de design.

---

## Regras de Negócio

- Documento (CPF/CNPJ) deve ser único por conta
- Uma conta só pode ser removida se não tiver nenhuma transação
- Transferência e Saque exigem saldo suficiente
- O valor de qualquer transação deve ser maior que zero
- Em uma transferência, a conta de origem e destino devem ser diferentes

---

## Licença

MIT

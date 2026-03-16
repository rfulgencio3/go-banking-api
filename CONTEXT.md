# Banking API — Contexto do Projeto

> Este documento destina-se a auxiliar IAs (ex: Claude, GPT) a compreender rapidamente o contexto, arquitetura e decisões de design do projeto.

---

## Visão Geral

`go-banking-api` é uma API REST bancária em Go, construída como referência arquitetural. Ela simula operações financeiras básicas: gestão de contas e transações entre elas. O armazenamento é **in-memory** (sem banco de dados externo), tornando o projeto ideal para testes, estudos e demonstrações.

---

## Tecnologias

| Componente | Tecnologia |
|---|---|
| Linguagem | Go 1.22 |
| Framework HTTP | Gin v1.10 |
| Documentação | Swagger (swaggo/swag) |
| Testes | testify (assert + mock) |
| IDs | google/uuid |
| Concorrência | sync.RWMutex (in-memory) |

---

## Arquitetura: Clean Architecture

O projeto segue estritamente Clean Architecture com 4 camadas concêntricas:

```
┌─────────────────────────────────────────────┐
│              Interface Layer                │
│     (HTTP Handlers, DTOs, Middleware)       │
├─────────────────────────────────────────────┤
│           Application Layer                 │
│              (Use Cases)                    │
├─────────────────────────────────────────────┤
│              Domain Layer                   │
│      (Entities, Repository Interfaces,      │
│              Domain Errors)                 │
├─────────────────────────────────────────────┤
│           Infrastructure Layer              │
│        (In-Memory Repositories)             │
└─────────────────────────────────────────────┘
```

### Regra de Dependência
As setas de dependência apontam **para dentro**: a camada de domínio não conhece nenhuma outra camada. Use Cases dependem apenas das interfaces definidas no domínio. A infraestrutura implementa essas interfaces.

---

## Estrutura de Pacotes

```
internal/
├── domain/
│   ├── entity/          # Account, Transaction — structs de domínio com comportamento
│   ├── repository/      # Interfaces dos repositórios (contratos)
│   └── errors/          # Erros de domínio tipados
├── usecase/
│   ├── account/         # CreateAccount, GetAccount, UpdateAccount, DeleteAccount
│   └── transaction/     # CreateTransaction, GetTransaction
├── infra/
│   └── repository/memory/  # Implementações in-memory com sync.RWMutex
└── interface/
    └── http/
        ├── handler/     # AccountHandler, TransactionHandler (injetados via interface)
        ├── dto/         # Request/Response DTOs com tags JSON e Swagger
        ├── middleware/  # Mapeamento de erros de domínio → HTTP status codes
        └── router.go    # Configuração de rotas Gin + Swagger
```

---

## Domínio

### Account
```go
type Account struct {
    ID        string
    Name      string
    Document  string    // CPF ou CNPJ
    Balance   float64
    CreatedAt time.Time
    UpdatedAt time.Time
}
```
**Comportamentos:** `Credit(amount)`, `Debit(amount)`, `HasSufficientBalance(amount)`

### Transaction
```go
type Transaction struct {
    ID            string
    FromAccountID *string          // nullable: nil em DEPOSIT
    ToAccountID   *string          // nullable: nil em WITHDRAW
    Amount        float64
    Type          TransactionType  // TRANSFER | DEPOSIT | WITHDRAW
    CreatedAt     time.Time
}
```

---

## Regras de Negócio

| Regra | Use Case | Erro |
|---|---|---|
| Document único | CreateAccount, UpdateAccount | `ErrDuplicateDocument` |
| Saldo >= Amount | CreateTransaction (TRANSFER/WITHDRAW) | `ErrInsufficientBalance` |
| from_account obrigatório | CreateTransaction (TRANSFER/WITHDRAW) | `ErrFromAccountRequired` |
| to_account obrigatório | CreateTransaction (TRANSFER/DEPOSIT) | `ErrToAccountRequired` |
| from ≠ to | CreateTransaction (TRANSFER) | `ErrSameAccount` |
| Amount > 0 | CreateTransaction | `ErrInvalidAmount` |
| Delete bloqueado | DeleteAccount | `ErrAccountHasTransactions` |

---

## Mapeamento de Erros HTTP

| Erro de Domínio | HTTP Status |
|---|---|
| ErrAccountNotFound, ErrTransactionNotFound | 404 Not Found |
| ErrInsufficientBalance | 422 Unprocessable Entity |
| ErrAccountHasTransactions, ErrDuplicateDocument, ErrSameAccount | 409 Conflict |
| ErrInvalidAmount, ErrFromAccountRequired, ErrToAccountRequired | 400 Bad Request |

---

## Endpoints

```
# Accounts
POST   /api/v1/accounts                        Cria uma conta
GET    /api/v1/accounts                        Lista todas as contas
GET    /api/v1/accounts/:id                    Busca conta por ID
PUT    /api/v1/accounts/:id                    Atualiza conta (name, document)
DELETE /api/v1/accounts/:id                    Remove conta (bloqueado se tem transações)

# Transactions
POST   /api/v1/transactions                    Cria uma transação
GET    /api/v1/transactions/:id                Busca transação por ID
GET    /api/v1/transactions/account/:account_id  Lista transações de uma conta

# Swagger
GET    /swagger/*any                           UI de documentação interativa
```

---

## Injeção de Dependência

O `main.go` é o único lugar onde as dependências concretas são instanciadas e injetadas. Handlers recebem interfaces (não structs concretas), permitindo fácil substituição nos testes:

```go
// main.go: instancia concretos
accountRepo := memory.NewAccountMemoryRepository()
createAccountUC := accountuc.NewCreateAccountUseCase(accountRepo)

// handler: recebe interface
type AccountCreator interface {
    Execute(input CreateAccountInput) (*CreateAccountOutput, error)
}
```

---

## Padrões Aplicados

- **Clean Architecture**: separação estrita por camadas com regra de dependência
- **SOLID**: SRP (cada use case tem uma responsabilidade), DIP (handlers dependem de interfaces), OCP (novos tipos de transação não quebram código existente)
- **Repository Pattern**: persistência abstraída via interfaces no domínio
- **DTO Pattern**: objetos de transferência para a camada HTTP, desacoplados das entidades
- **Domain Errors**: erros tipados e semânticos, mapeados centralmente para HTTP

---

## Testes

```
tests/
├── mock/               # Mocks de repositórios (testify/mock)
├── usecase/            # Testes dos use cases com repositórios mockados
└── handler/            # Testes dos handlers com use cases mockados (httptest)
```

**Cobertura alvo:** ~80% nas camadas de use case e handler.

```bash
go test ./tests/... -v -cover
```

---

## Como Executar

```bash
# 1. Instalar dependências
go mod tidy

# 2. Gerar docs Swagger (requer swag CLI)
swag init -g cmd/main.go --output docs

# 3. Executar
go run cmd/main.go

# Acesse: http://localhost:8080/swagger/index.html
```

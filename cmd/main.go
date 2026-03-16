// @title           Banking API
// @version         1.0
// @description     API bancária simples com operações de conta e transações financeiras.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Banking API Support
// @contact.email  support@banking-api.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
package main

import (
	"log"

	"github.com/go-banking-api/internal/infra/repository/memory"
	httpinterface "github.com/go-banking-api/internal/interface/http"
	"github.com/go-banking-api/internal/interface/http/handler"
	accountuc "github.com/go-banking-api/internal/usecase/account"
	transactionuc "github.com/go-banking-api/internal/usecase/transaction"
)

func main() {
	// Repositories (in-memory)
	accountRepo := memory.NewAccountMemoryRepository()
	transactionRepo := memory.NewTransactionMemoryRepository()

	// Account Use Cases
	createAccountUC := accountuc.NewCreateAccountUseCase(accountRepo)
	getAccountUC := accountuc.NewGetAccountUseCase(accountRepo)
	updateAccountUC := accountuc.NewUpdateAccountUseCase(accountRepo)
	deleteAccountUC := accountuc.NewDeleteAccountUseCase(accountRepo, transactionRepo)

	// Transaction Use Cases
	createTransactionUC := transactionuc.NewCreateTransactionUseCase(accountRepo, transactionRepo)
	getTransactionUC := transactionuc.NewGetTransactionUseCase(transactionRepo)

	// Handlers
	accountHandler := handler.NewAccountHandler(handler.AccountUseCases{
		Create: createAccountUC,
		Get:    getAccountUC,
		Update: updateAccountUC,
		Delete: deleteAccountUC,
	})

	transactionHandler := handler.NewTransactionHandler(handler.TransactionUseCases{
		Create: createTransactionUC,
		Get:    getTransactionUC,
	})

	// Router
	router := httpinterface.NewRouter(accountHandler, transactionHandler)

	log.Println("Banking API running on http://localhost:8080")
	log.Println("Swagger UI: http://localhost:8080/swagger/index.html")

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/visa/transaction-routine/internal/handlers"
	"github.com/visa/transaction-routine/internal/repository"
	"github.com/visa/transaction-routine/internal/service"
	"github.com/visa/transaction-routine/pkg/database"
)

func main() {
	port := getEnv("APP_PORT", "8080")
	dbPath := getEnv("DB_PATH", "./data/transactions.db")
	ginMode := getEnv("GIN_MODE", gin.ReleaseMode)

	gin.SetMode(ginMode)

	if err := database.Connect(dbPath); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()
	db := database.GetDB()
	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	accountService := service.NewAccountService(accountRepo)
	transactionService := service.NewTransactionService(transactionRepo, accountRepo)
	accountHandler := handlers.NewAccountHandler(accountService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)
	router := setupRouter(accountHandler, transactionHandler)
	log.Printf("Starting server on port %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRouter(accountHandler *handlers.AccountHandler, transactionHandler *handlers.TransactionHandler) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})
	api := router.Group("/")
	{
		api.POST("/accounts", accountHandler.CreateAccount)
		api.GET("/accounts/:accountId", accountHandler.GetAccount)
		api.POST("/transactions", transactionHandler.CreateTransaction)
	}

	return router
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

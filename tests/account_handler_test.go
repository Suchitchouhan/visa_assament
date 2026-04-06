package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/visa/transaction-routine/internal/handlers"
	"github.com/visa/transaction-routine/internal/models"
	"github.com/visa/transaction-routine/internal/repository"
	"github.com/visa/transaction-routine/internal/service"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	if err := db.AutoMigrate(
		&models.Account{},
		&models.OperationType{},
		&models.Transaction{},
	); err != nil {
		t.Fatalf("Failed to migrate tables: %v", err)
	}

	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	accountService := service.NewAccountService(accountRepo)
	transactionService := service.NewTransactionService(transactionRepo, accountRepo)

	accountHandler := handlers.NewAccountHandler(accountService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	router := gin.New()
	router.POST("/accounts", accountHandler.CreateAccount)
	router.GET("/accounts/:accountId", accountHandler.GetAccount)
	router.POST("/transactions", transactionHandler.CreateTransaction)

	return router, db
}

func TestAccountHandler_CreateAccount(t *testing.T) {
	router, _ := setupTestRouter(t)

	tests := []struct {
		name           string
		body           interface{}
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "Valid account creation",
			body: map[string]string{
				"document_number": "12345678900",
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var account models.Account
				err := json.Unmarshal(w.Body.Bytes(), &account)
				assert.NoError(t, err)
				assert.Equal(t, "12345678900", account.DocumentNumber)
				assert.Greater(t, account.AccountID, uint(0))
			},
		},
		{
			name:           "Missing document number",
			body:           map[string]string{},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Duplicate document number",
			body: map[string]string{
				"document_number": "12345678900",
			},
			expectedStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, _ := json.Marshal(tt.body)
			req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkResponse != nil {
				tt.checkResponse(t, w)
			}
		})
	}
}

func TestAccountHandler_GetAccount(t *testing.T) {
	router, _ := setupTestRouter(t)

	// Create a test account
	body := map[string]string{"document_number": "12345678900"}
	bodyBytes, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createdAccount models.Account
	json.Unmarshal(w.Body.Bytes(), &createdAccount)

	tests := []struct {
		name           string
		accountID      string
		expectedStatus int
	}{
		{
			name:           "Existing account",
			accountID:      "1",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Non-existing account",
			accountID:      "9999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Invalid account ID",
			accountID:      "invalid",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/accounts/"+tt.accountID, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var account models.Account
				err := json.Unmarshal(w.Body.Bytes(), &account)
				assert.NoError(t, err)
				assert.Equal(t, "12345678900", account.DocumentNumber)
			}
		})
	}
}

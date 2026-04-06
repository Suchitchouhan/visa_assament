package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/visa/transaction-routine/internal/models"
)

func TestTransactionHandler_CreateTransaction(t *testing.T) {
	router, _ := setupTestRouter(t)

	// Create a test account first
	accountBody := map[string]string{"document_number": "12345678900"}
	accountBytes, _ := json.Marshal(accountBody)
	req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(accountBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var account models.Account
	json.Unmarshal(w.Body.Bytes(), &account)
}

func TestTransactionHandler_CreateTransactionValidation(t *testing.T) {
	router, _ := setupTestRouter(t)

	// Create a test account
	accountBody := map[string]string{"document_number": "12345678900"}
	accountBytes, _ := json.Marshal(accountBody)
	req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(accountBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var account models.Account
	json.Unmarshal(w.Body.Bytes(), &account)

	tests := []struct {
		name           string
		body           interface{}
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "Valid normal purchase",
			body: map[string]interface{}{
				"account_id":        account.AccountID,
				"operation_type_id": models.NormalPurchase,
				"amount":            50.0,
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var transaction models.Transaction
				err := json.Unmarshal(w.Body.Bytes(), &transaction)
				assert.NoError(t, err)
				assert.Equal(t, account.AccountID, transaction.AccountID)
				assert.Equal(t, uint(models.NormalPurchase), transaction.OperationTypeID)
				assert.Equal(t, -50.0, transaction.Amount) // Should be negative
			},
		},
		{
			name: "Valid credit voucher",
			body: map[string]interface{}{
				"account_id":        account.AccountID,
				"operation_type_id": models.CreditVoucher,
				"amount":            123.45,
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var transaction models.Transaction
				err := json.Unmarshal(w.Body.Bytes(), &transaction)
				assert.NoError(t, err)
				assert.Equal(t, 123.45, transaction.Amount) // Should be positive
			},
		},
		{
			name: "Valid withdrawal",
			body: map[string]interface{}{
				"account_id":        account.AccountID,
				"operation_type_id": models.Withdrawal,
				"amount":            18.7,
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var transaction models.Transaction
				err := json.Unmarshal(w.Body.Bytes(), &transaction)
				assert.NoError(t, err)
				assert.Equal(t, -18.7, transaction.Amount) // Should be negative
			},
		},
		{
			name: "Valid purchase with installments",
			body: map[string]interface{}{
				"account_id":        account.AccountID,
				"operation_type_id": models.PurchaseWithInstallments,
				"amount":            100.0,
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var transaction models.Transaction
				err := json.Unmarshal(w.Body.Bytes(), &transaction)
				assert.NoError(t, err)
				assert.Equal(t, -100.0, transaction.Amount) // Should be negative
			},
		},
		{
			name: "Non-existing account",
			body: map[string]interface{}{
				"account_id":        9999,
				"operation_type_id": models.NormalPurchase,
				"amount":            50.0,
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Invalid operation type",
			body: map[string]interface{}{
				"account_id":        account.AccountID,
				"operation_type_id": 99,
				"amount":            50.0,
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Zero amount",
			body: map[string]interface{}{
				"account_id":        account.AccountID,
				"operation_type_id": models.NormalPurchase,
				"amount":            0,
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Missing required fields",
			body:           map[string]interface{}{},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, _ := json.Marshal(tt.body)
			req, _ := http.NewRequest("POST", "/transactions", bytes.NewBuffer(bodyBytes))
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

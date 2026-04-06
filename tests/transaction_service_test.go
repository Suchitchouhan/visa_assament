package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/visa/transaction-routine/internal/models"
	"github.com/visa/transaction-routine/internal/repository"
	"github.com/visa/transaction-routine/internal/service"
)

func TestTransactionService_CreateTransaction(t *testing.T) {
	db := setupTestDB(t)
	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	accountSvc := service.NewAccountService(accountRepo)
	transactionSvc := service.NewTransactionService(transactionRepo, accountRepo)

	// Create a test account
	account, err := accountSvc.CreateAccount("12345678900")
	assert.NoError(t, err)

	tests := []struct {
		name            string
		accountID       uint
		operationTypeID uint
		amount          float64
		wantErr         bool
		expectedErr     error
		expectedAmount  float64
	}{
		{
			name:            "Normal purchase - positive amount becomes negative",
			accountID:       account.AccountID,
			operationTypeID: models.NormalPurchase,
			amount:          50.0,
			wantErr:         false,
			expectedErr:     nil,
			expectedAmount:  -50.0,
		},

		{
			name:            "Credit voucher - positive amount stays positive",
			accountID:       account.AccountID,
			operationTypeID: models.CreditVoucher,
			amount:          100.0,
			wantErr:         false,
			expectedErr:     nil,
			expectedAmount:  100.0,
		},
		{
			name:            "Invalid operation type",
			accountID:       account.AccountID,
			operationTypeID: 99, // Invalid
			amount:          50.0,
			wantErr:         true,
			expectedErr:     service.ErrInvalidOperationType,
		},
		{
			name:            "Zero amount",
			accountID:       account.AccountID,
			operationTypeID: models.NormalPurchase,
			amount:          0.0,
			wantErr:         true,
			expectedErr:     service.ErrInvalidAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transaction, err := transactionSvc.CreateTransaction(tt.accountID, tt.operationTypeID, tt.amount)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != nil {
					assert.ErrorIs(t, err, tt.expectedErr)
				}
				assert.Nil(t, transaction)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, transaction)
				assert.Equal(t, tt.expectedAmount, transaction.Amount)
			}
		})
	}
}

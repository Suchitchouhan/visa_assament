package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/visa/transaction-routine/internal/models"
	"github.com/visa/transaction-routine/internal/repository"
	"github.com/visa/transaction-routine/internal/service"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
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
	return db
}

func TestAccountService_CreateAccount(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewAccountRepository(db)
	svc := service.NewAccountService(repo)

	tests := []struct {
		name           string
		documentNumber string
		wantErr        bool
		expectedErr    error
	}{
		{
			name:           "Valid account creation",
			documentNumber: "12345678900",
			wantErr:        false,
		},
		{
			name:           "Empty document number",
			documentNumber: "",
			wantErr:        true,
			expectedErr:    service.ErrInvalidDocumentNumber,
		},
		{
			name:           "Duplicate account",
			documentNumber: "12345678900",
			wantErr:        true,
			expectedErr:    service.ErrAccountAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := svc.CreateAccount(tt.documentNumber)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != nil {
					assert.ErrorIs(t, err, tt.expectedErr)
				}
				assert.Nil(t, account)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, account)
				assert.Equal(t, tt.documentNumber, account.DocumentNumber)
				assert.Greater(t, account.AccountID, uint(0))
			}
		})
	}
}

func TestAccountService_GetAccountByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewAccountRepository(db)
	svc := service.NewAccountService(repo)

	account, err := svc.CreateAccount("12345678900")
	assert.NoError(t, err)

	tests := []struct {
		name    string
		id      uint
		wantErr bool
	}{
		{
			name:    "Existing account",
			id:      account.AccountID,
			wantErr: false,
		},
		{
			name:    "Non-existing account",
			id:      9999,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.GetAccountByID(tt.id)
			if tt.wantErr {
				assert.Error(t, err)
				assert.ErrorIs(t, err, service.ErrAccountNotFound)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.id, result.AccountID)
			}
		})
	}
}

func TestAccountService_GetAllAccounts(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewAccountRepository(db)
	svc := service.NewAccountService(repo)

	_, err := svc.CreateAccount("11111111111")
	assert.NoError(t, err)
	_, err = svc.CreateAccount("22222222222")
	assert.NoError(t, err)

	accounts, err := svc.GetAllAccounts()
	assert.NoError(t, err)
	assert.Len(t, accounts, 2)
}

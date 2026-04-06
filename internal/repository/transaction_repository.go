package repository

import (
	"errors"

	"github.com/visa/transaction-routine/internal/models"
	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(transaction *models.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *TransactionRepository) FindByID(id uint) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.Where("transaction_id = ?", id).First(&transaction).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &transaction, nil
}

func (r *TransactionRepository) FindByAccountID(accountID uint) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.Where("account_id = ?", accountID).
		Order("event_date DESC").
		Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) GetAll() ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.Order("event_date DESC").Find(&transactions).Error
	return transactions, err
}

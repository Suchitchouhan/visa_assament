package service

import (
	"errors"
	"fmt"
	"math"

	"github.com/visa/transaction-routine/internal/models"
	"github.com/visa/transaction-routine/internal/repository"
)

var (
	ErrTransactionNotFound  = errors.New("transaction not found")
	ErrInvalidAmount        = errors.New("invalid amount")
	ErrInvalidOperationType = errors.New("invalid operation type")
)

type TransactionService struct {
	repo        *repository.TransactionRepository
	accountRepo *repository.AccountRepository
}

func NewTransactionService(repo *repository.TransactionRepository, accountRepo *repository.AccountRepository) *TransactionService {
	return &TransactionService{
		repo:        repo,
		accountRepo: accountRepo,
	}
}

func (s *TransactionService) CreateTransaction(accountID, operationTypeID uint, amount float64) (*models.Transaction, error) {
	if operationTypeID < 1 || operationTypeID > 4 {
		return nil, ErrInvalidOperationType
	}

	if amount == 0 {
		return nil, ErrInvalidAmount
	}

	account, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to check account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	finalAmount := amount
	if models.IsNegativeOperation(operationTypeID) {
		finalAmount = -math.Abs(amount)
	} else {
		finalAmount = math.Abs(amount)
	}

	transaction := &models.Transaction{
		AccountID:       accountID,
		OperationTypeID: operationTypeID,
		Amount:          finalAmount,
	}

	if err := s.repo.Create(transaction); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return transaction, nil
}

func (s *TransactionService) GetTransactionByID(id uint) (*models.Transaction, error) {
	transaction, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	if transaction == nil {
		return nil, ErrTransactionNotFound
	}

	return transaction, nil
}

func (s *TransactionService) GetTransactionsByAccountID(accountID uint) ([]models.Transaction, error) {
	account, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to check account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	return s.repo.FindByAccountID(accountID)
}

func (s *TransactionService) GetAllTransactions() ([]models.Transaction, error) {
	return s.repo.GetAll()
}

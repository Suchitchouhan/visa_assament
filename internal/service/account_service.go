package service

import (
	"errors"
	"fmt"
	"github.com/visa/transaction-routine/internal/models"
	"github.com/visa/transaction-routine/internal/repository"
)

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account with this document number already exists")
	ErrInvalidDocumentNumber = errors.New("invalid document number")
)

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) CreateAccount(documentNumber string) (*models.Account, error) {
	if documentNumber == "" {
		return nil, ErrInvalidDocumentNumber
	}

	existing, err := s.repo.FindByDocumentNumber(documentNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing account: %w", err)
	}

	if existing != nil {
		return nil, ErrAccountAlreadyExists
	}

	account := &models.Account{
		DocumentNumber: documentNumber,
	}

	if err := s.repo.Create(account); err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	return account, nil
}

func (s *AccountService) GetAccountByID(id uint) (*models.Account, error) {
	account, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	if account == nil {
		return nil, ErrAccountNotFound
	}

	return account, nil
}

func (s *AccountService) GetAllAccounts() ([]models.Account, error) {
	return s.repo.GetAll()
}
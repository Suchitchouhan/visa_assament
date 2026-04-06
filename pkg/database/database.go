package database

import (
	"fmt"
	"log"
	"os"

	"github.com/visa/transaction-routine/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect(dbPath string) error {
	var err error

	dir := dbPath[:len(dbPath)-len("/transactions.db")]
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	DB, err = gorm.Open(sqlite.Open(dbPath), config)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	if err := DB.AutoMigrate(
		&models.Account{},
		&models.OperationType{},
		&models.Transaction{},
	); err != nil {
		return fmt.Errorf("failed to migrate tables: %w", err)
	}

	if err := seedOperationTypes(); err != nil {
		return fmt.Errorf("failed to seed operation types: %w", err)
	}

	log.Printf("Database connected successfully: %s", dbPath)
	return nil
}

func GetDB() *gorm.DB {
	return DB
}

func Close() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func seedOperationTypes() error {
	operationTypes := models.GetDefaultOperationTypes()

	for _, opType := range operationTypes {
		// Check if operation type already exists
		var existing models.OperationType
		if err := DB.Where("operation_type_id = ?", opType.OperationTypeID).First(&existing).Error; err != nil {
			if err.Error() == "record not found" {
				// Insert new operation type
				if err := DB.Create(&opType).Error; err != nil {
					return fmt.Errorf("failed to insert operation type %d: %w", opType.OperationTypeID, err)
				}
				log.Printf("Inserted operation type: %d - %s", opType.OperationTypeID, opType.Description)
			} else {
				return err
			}
		} else {
			log.Printf("Operation type already exists: %d - %s", opType.OperationTypeID, opType.Description)
		}
	}

	return nil
}

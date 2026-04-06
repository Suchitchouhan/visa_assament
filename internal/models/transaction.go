package models

import (
	"time"
)

type Transaction struct {
	TransactionID   uint          `gorm:"primaryKey;column:transaction_id" json:"transaction_id"`
	AccountID       uint          `gorm:"not null;column:account_id;index" json:"account_id"`
	OperationTypeID uint          `gorm:"not null;column:operation_type_id" json:"operation_type_id"`
	Amount          float64       `gorm:"not null;column:amount" json:"amount"`
	EventDate       time.Time     `gorm:"not null;column:event_date;index" json:"event_date"`
	CreatedAt       time.Time     `gorm:"autoCreateTime" json:"-"`
	Account         Account       `gorm:"foreignKey:AccountID;references:AccountID" json:"-"`
	OperationType   OperationType `gorm:"foreignKey:OperationTypeID;references:OperationTypeID" json:"-"`
}

func (Transaction) TableName() string {
	return "transactions"
}

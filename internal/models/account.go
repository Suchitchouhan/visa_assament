package models

import (
	"time"
)

type Account struct {
	AccountID      uint      `gorm:"primaryKey;column:account_id" json:"account_id"`
	DocumentNumber string    `gorm:"unique;not null;column:document_number" json:"document_number"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"-"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"-"`
}

func (Account) TableName() string {
	return "accounts"
}

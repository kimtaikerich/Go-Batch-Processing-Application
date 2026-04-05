package models

import (
	"time"
)

type Status string

const (
	StatusPending          Status = "PENDING"
	StatusValidationFailed Status = "VALIDATION_FAILED"
	StatusTransferSuccess  Status = "TRANSFER_SUCCESS"
	StatusTransferFailed   Status = "TRANSFER_FAILED"
)

type TransferRecord struct {
	ID            uint    `gorm:"primaryKey"`
	Amount        float64 `gorm:"type:decimal(10,2)"`
	AccountNumber string  `gorm:"type:varchar(100)"`
	MNOCode       string  `gorm:"column:mno_code;type:varchar(50)"`
	ClientCode    string  `gorm:"column:client_code;type:varchar(50)"`
	Status        Status  `gorm:"type:varchar(50);index"`
	ErrorMessage  string  `gorm:"type:text"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

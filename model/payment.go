package model

import "time"

type Payment struct {
	ID             uint `gorm:"primaryKey"`
	OrderID        uint
	Method         string
	Amount         float64
	TransactionRef string
	PaidAt         time.Time
}

func (Payment) TableName() string { return "payment" }

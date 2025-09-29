package model

import "time"

type StockMovement struct {
	ID        uint `gorm:"primaryKey"`
	ProductID uint
	QtyChange int
	Note      string
	CreatedAt time.Time
}

func (StockMovement) TableName() string { return "stock_movements" }

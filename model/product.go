package model

import "time"

type Product struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	CategoryID  uint8     `gorm:"not null;index"`
	Name        string    `gorm:"type:varchar(120);not null;index"`
	Description string    `gorm:"type:varchar(255)"`
	Code        *string   `gorm:"type:varchar(40);uniqueIndex"`
	Price       float64   `gorm:"type:decimal(12,2);not null;default:0"`
	StockQty    uint32    `gorm:"not null;default:0"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   *time.Time
}

func (Product) TableName() string { return "products" }

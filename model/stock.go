package model

import "time"

type Stock struct {
	ID        uint `gorm:"primaryKey"`
	ProductID uint
	Product   Product
	Quantity  int
	UpdatedAt time.Time
}

func (Stock) TableName() string { return "stock" }

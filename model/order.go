package model

import "time"

type Order struct {
	ID         uint `gorm:"primaryKey"`
	TableID    *uint
	TableNo    *string
	GuestName  string
	GuestPhone string
	Status     string `gorm:"type:order_status;default:'pending'"`
	Total      float64
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Items      []OrderItem `gorm:"foreignKey:OrderID"`
	Payment    *Payment    `gorm:"foreignKey:OrderID"`
}

type OrderItem struct {
	ID        uint `gorm:"primaryKey"`
	OrderID   uint
	ProductID uint
	Product   Product
	Qty       int
	PriceEach float64
}

func (Order) TableName() string { return "orders" }

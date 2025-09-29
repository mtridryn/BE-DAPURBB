package model

import "time"

type Category struct {
	ID        uint8     `gorm:"primaryKey;type:tinyint unsigned"`
	Name      string    `gorm:"type:varchar(50);not null"`
	Code      string    `gorm:"type:varchar(20);uniqueIndex;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt *time.Time
}

func (Category) TableName() string { return "categories" }

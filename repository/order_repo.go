package repository

import (
	"be-dapurbundabahagia/model"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository { return &OrderRepository{db: db} }

func (r *OrderRepository) Create(o *model.Order) error {
	return r.db.Create(o).Error
}

func (r *OrderRepository) GetByID(id uint) (*model.Order, error) {
	var o model.Order
	if err := r.db.Preload("Items.Product").Preload("Payment").First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepository) Update(o *model.Order) error {
	return r.db.Save(o).Error
}

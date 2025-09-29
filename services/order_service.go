package services

import (
	"fmt"
	"time"
	"be-dapurbundabahagia/model"
	"be-dapurbundabahagia/repository"
	"gorm.io/gorm"
)
type OrderService struct {
	repo *repository.OrderRepository
	db   *gorm.DB
}

func NewOrderService(repo *repository.OrderRepository, db *gorm.DB) *OrderService {
	return &OrderService{repo: repo, db: db}
}

func (s *OrderService) CreateOrder(o *model.Order) error {
	var total float64
	for i := range o.Items {
		total += float64(o.Items[i].Qty) * o.Items[i].PriceEach
	}
	o.Total = total
	o.CreatedAt = time.Now()

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(o).Error; err != nil {
			return err
		}

		for _, it := range o.Items {
			var stock model.Stock
			if err := tx.Where("product_id = ?", it.ProductID).First(&stock).Error; err != nil {
				return err
			}
			if stock.Quantity < it.Qty {
				return fmt.Errorf("stok tidak cukup untuk product_id=%d", it.ProductID)
			}
			stock.Quantity -= it.Qty
			if err := tx.Save(&stock).Error; err != nil {
				return err
			}

			mov := model.StockMovement{ProductID: it.ProductID, QtyChange: -it.Qty, Note: "order created", CreatedAt: time.Now()}
			if err := tx.Create(&mov).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *OrderService) UpdateStatus(orderID uint, newStatus string) error {
	o, err := s.repo.GetByID(orderID)
	if err != nil {
		return err
	}
	o.Status = newStatus
	o.UpdatedAt = time.Now()
	return s.repo.Update(o)
}

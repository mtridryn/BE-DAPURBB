package handler

import (
	"be-dapurbundabahagia/services"
	"github.com/gofiber/fiber/v2"
)

type OrderHandler struct {
	OrderSvc *services.OrderService
}

func NewOrderHandler(orderSvc *services.OrderService) *OrderHandler {
	return &OrderHandler{OrderSvc: orderSvc}
}

func (h *OrderHandler) CreateOrder(c *fiber.Ctx) error {
	// Implementasi logika pembuatan order
	return nil
}

func (h *OrderHandler) UpdateStatus(c *fiber.Ctx) error {
	// Implementasi logika update status order
	return nil
}

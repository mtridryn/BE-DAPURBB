package handler

import (
	"strconv"
	"time"

	"be-dapurbundabahagia/model"
	"be-dapurbundabahagia/services"
	"be-dapurbundabahagia/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type PaymentHandler struct {
	PaySvc *services.PaymentService
	DB     *gorm.DB
	MT     *utils.MidtransClient
}

func NewPaymentHandler(ps *services.PaymentService, db *gorm.DB, mt *utils.MidtransClient) *PaymentHandler {
	return &PaymentHandler{PaySvc: ps, DB: db, MT: mt}
}

type payReq struct {
	Method string `json:"method"` // "cash" or "midtrans"
}

func (h *PaymentHandler) Pay(c *fiber.Ctx) error {
	idParam := c.Params("id")
	oid, _ := strconv.Atoi(idParam)

	var o model.Order
	if err := h.DB.Preload("Items").First(&o, oid).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "order not found"})
	}

	var req payReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if req.Method == "cash" {
		p, err := h.PaySvc.PayCash(uint(oid), o.Total)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		// generate billing PDF bytes
		pdfBytes, _ := utils.GenerateBillingPDF(&o, p)
		// we can return base64, or save file & return URL; here return success + pdf as base64 (simpler)
		return c.JSON(fiber.Map{"status": "paid", "payment_id": p.ID, "billing_pdf": pdfBytes})
	}

	if req.Method == "midtrans" {
		url, p, err := h.PaySvc.PayMidtrans(uint(oid), o.Total)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"payment_url": url, "payment_id": p.ID})
	}
	return c.Status(400).JSON(fiber.Map{"error": "invalid method"})
}

// midtrans callback (simple stub)
type midtransCallbackReq struct {
	OrderID uint   `json:"order_id"`
	Ref     string `json:"transaction_ref"`
	Status  string `json:"status"`
}

func (h *PaymentHandler) MidtransCallback(c *fiber.Ctx) error {
	var cb midtransCallbackReq
	if err := c.BodyParser(&cb); err != nil {
		return c.Status(400).SendString(err.Error())
	}

	// verify signature in real impl
	if cb.Status == "success" {
		if err := h.PaySvc.ConfirmMidtrans(cb.OrderID, cb.Ref, time.Now()); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		// load order to generate billing if needed
		var o model.Order
		h.DB.Preload("Items").First(&o, cb.OrderID)
		var p model.Payment
		h.DB.Where("order_id = ? AND transaction_ref = ?", cb.OrderID, cb.Ref).First(&p)
		pdfBytes, _ := utils.GenerateBillingPDF(&o, &p)
		_ = pdfBytes // in real impl: save or send to email
	}
	return c.SendStatus(200)
}

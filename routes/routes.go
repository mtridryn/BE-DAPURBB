package routes

import (
	"be-dapurbundabahagia/config"
	"be-dapurbundabahagia/handler"
	"be-dapurbundabahagia/repository"
	"be-dapurbundabahagia/services"
	"be-dapurbundabahagia/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterRoutes(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	// Note: we used migrations.InitDB to return *gorm.DB
	gdb := db // type is *gorm.DB (if you followed code above)

	// Repos
	orderRepo := repository.NewOrderRepository(gdb)
	userRepo := repository.NewUserRepository(gdb)

	// Services
	orderSvc := services.NewOrderService(orderRepo, gdb)
	mt := utils.NewMidtransClient(cfg.MidtransServerKey)
	paySvc := services.NewPaymentService(gdb, orderRepo, mt)
	// Handlers
	orderH := handler.NewOrderHandler(orderSvc)
	payH := handler.NewPaymentHandler(paySvc, gdb, mt)
	authH := handler.NewAuthHandler(gdb, userRepo, cfg.JWTSecret)

	api := app.Group("/api")
	api.Post("/orders", orderH.CreateOrder)
	api.Patch("/orders/:id/status", orderH.UpdateStatus) // add auth middleware in real impl
	api.Post("/orders/:id/pay", payH.Pay)
	api.Post("/payments/midtrans/callback", payH.MidtransCallback)
	api.Post("/auth/login", authH.Login)
}

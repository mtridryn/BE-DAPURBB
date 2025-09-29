package services

import (
	"time"

	"be-dapurbundabahagia/model"
	"be-dapurbundabahagia/repository"
	"be-dapurbundabahagia/utils"

	"gorm.io/gorm"
)

type PaymentService struct {
	db     *gorm.DB
	orderR *repository.OrderRepository
	// midtrans client could be injected
	mt *utils.MidtransClient
}

func NewPaymentService(db *gorm.DB, orderR *repository.OrderRepository, mt *utils.MidtransClient) *PaymentService {
	return &PaymentService{db: db, orderR: orderR, mt: mt}
}

// Cash payment
func (s *PaymentService) PayCash(orderID uint, amount float64) (*model.Payment, error) {
	o, err := s.orderR.GetByID(orderID)
	if err != nil {
		return nil, err
	}

	p := &model.Payment{
		OrderID: orderID,
		Method:  "cash",
		Amount:  amount,
		PaidAt:  time.Now(),
	}

	if err := s.db.Create(p).Error; err != nil {
		return nil, err
	}

	o.Status = "paid_pending_delivery"
	o.Payment = p
	if err := s.orderR.Update(o); err != nil {
		return nil, err
	}

	return p, nil
}

// Midtrans (create transaction) - stub
func (s *PaymentService) PayMidtrans(orderID uint, amount float64) (string, *model.Payment, error) {
	// create payment row with method midtrans, transaction_ref later
	p := &model.Payment{OrderID: orderID, Method: "midtrans", Amount: amount}
	if err := s.db.Create(p).Error; err != nil {
		return "", nil, err
	}

	// create midtrans transaction (stubbed)
	url, err := s.mt.CreateTransaction(orderID, amount)
	if err != nil {
		return "", nil, err
	}

	// store transaction ref as url for now
	p.TransactionRef = url
	s.db.Save(p)
	return url, p, nil
}

// Called by webhook when success
func (s *PaymentService) ConfirmMidtrans(orderID uint, transactionRef string, paidAt time.Time) error {
	// find payment
	var p model.Payment
	if err := s.db.Where("order_id = ? AND transaction_ref = ?", orderID, transactionRef).First(&p).Error; err != nil {
		return err
	}
	p.PaidAt = paidAt
	if err := s.db.Save(&p).Error; err != nil {
		return err
	}

	// update order
	o, err := s.orderR.GetByID(orderID)
	if err != nil {
		return err
	}
	o.Status = "paid_pending_delivery"
	o.Payment = &p
	return s.orderR.Update(o)
}

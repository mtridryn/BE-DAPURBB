package utils

import "fmt"

type MidtransClient struct {
	ServerKey string
}

func NewMidtransClient(key string) *MidtransClient { return &MidtransClient{ServerKey: key} }

// CreateTransaction returns a redirect/payment url (stub)
func (m *MidtransClient) CreateTransaction(orderID uint, amount float64) (string, error) {
	// In real implementation: call midtrans-go SDK and create transaction
	return "https://app.sandbox.midtrans.com/snap/v2/vtweb/FAKE-TRANSACTION-" + fmt.Sprint(orderID), nil
}

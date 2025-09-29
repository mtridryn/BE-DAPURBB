package utils

import (
	"bytes"
	"encoding/base64"
	"fmt"

	"be-dapurbundabahagia/model"

	"github.com/jung-kurt/gofpdf"
)

func GenerateBillingPDF(order *model.Order, payment *model.Payment) (string, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Dapur Bunda Bahagia - Nota")
	pdf.Ln(12)
	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 8, "Order ID: "+fmt.Sprint(order.ID))
	pdf.Ln(8)
	pdf.Cell(40, 8, "Customer: "+order.GuestName)
	pdf.Ln(8)
	pdf.Cell(40, 8, "Phone: "+order.GuestPhone)
	pdf.Ln(12)
	pdf.Cell(40, 8, "Items:")
	pdf.Ln(8)
	for _, it := range order.Items {
		line := fmt.Sprintf("%s x%d - %.2f", it.Product.Name, it.Qty, it.PriceEach)
		pdf.Cell(0, 7, line)
		pdf.Ln(7)
	}
	pdf.Ln(8)
	pdf.Cell(40, 8, fmt.Sprintf("Total: %.2f", order.Total))
	if payment != nil {
		pdf.Ln(8)
		pdf.Cell(40, 8, "Payment Method: "+payment.Method)
	}
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return "", err
	}
	// return base64 string to embed in JSON (simple)
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

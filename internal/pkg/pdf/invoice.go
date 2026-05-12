package pdf

import (
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"
	"zaza/internal/domain/entity"
	"zaza/internal/pkg/currency"
)

// GenerateInvoice creates a PDF invoice for the given order
func GenerateInvoice(order *entity.Order) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// 1. Header
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(190, 10, "ZAZA E-COMMERCE - INVOICE", "0", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(190, 5, "Order ID: "+fmt.Sprintf("#ORD-%05d", order.ID), "0", 1, "R", false, 0, "")
	pdf.CellFormat(190, 5, "Date: "+order.CreatedAt.Format("02 Jan 2006 15:04"), "0", 1, "R", false, 0, "")
	pdf.CellFormat(190, 5, "Status: "+order.Status, "0", 1, "R", false, 0, "")
	pdf.Ln(10)

	// 2. Customer & Address Details
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(100, 7, "Billed To:", "0", 1, "L", false, 0, "")
	
	pdf.SetFont("Arial", "", 10)
	if order.Address != nil {
		pdf.CellFormat(100, 5, order.Address.Recipient, "0", 1, "L", false, 0, "")
		pdf.CellFormat(100, 5, order.Address.Phone, "0", 1, "L", false, 0, "")
		pdf.CellFormat(100, 5, order.Address.AddressLine1, "0", 1, "L", false, 0, "")
		if order.Address.AddressLine2 != "" {
			pdf.CellFormat(100, 5, order.Address.AddressLine2, "0", 1, "L", false, 0, "")
		}
		pdf.CellFormat(100, 5, fmt.Sprintf("%s, %s - %s", order.Address.City, order.Address.Province, order.Address.PostalCode), "0", 1, "L", false, 0, "")
	} else {
		// Fallback if address object isn't preloaded
		pdf.CellFormat(100, 5, fmt.Sprintf("User ID: %d", order.UserID), "0", 1, "L", false, 0, "")
	}
	pdf.Ln(10)

	// 3. Payment Details
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(100, 7, "Payment Details:", "0", 1, "L", false, 0, "")
	
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(100, 5, "Method: "+order.PaymentMethod, "0", 1, "L", false, 0, "")
	if order.MidtransPaymentType != "" {
		pdf.CellFormat(100, 5, "Type: "+order.MidtransPaymentType, "0", 1, "L", false, 0, "")
	}
	pdf.Ln(10)

	// 4. Order Items Table Headers
	pdf.SetFont("Arial", "B", 10)
	pdf.SetFillColor(240, 240, 240) // light gray
	pdf.CellFormat(10, 8, "#", "1", 0, "C", true, 0, "")
	pdf.CellFormat(90, 8, "Item Description", "1", 0, "L", true, 0, "")
	pdf.CellFormat(30, 8, "Price", "1", 0, "R", true, 0, "")
	pdf.CellFormat(20, 8, "Qty", "1", 0, "C", true, 0, "")
	pdf.CellFormat(40, 8, "Subtotal", "1", 1, "R", true, 0, "")

	// 5. Order Items Data
	pdf.SetFont("Arial", "", 10)
	for i, item := range order.Items {
		pdf.CellFormat(10, 8, fmt.Sprintf("%d", i+1), "1", 0, "C", false, 0, "")
		
		// Handle long product names
		name := item.ProductName
		if len(name) > 45 {
			name = name[:42] + "..."
		}
		pdf.CellFormat(90, 8, name, "1", 0, "L", false, 0, "")
		
		pdf.CellFormat(30, 8, currency.FormatIDR(item.ProductPrice), "1", 0, "R", false, 0, "")
		pdf.CellFormat(20, 8, fmt.Sprintf("%d", item.Quantity), "1", 0, "C", false, 0, "")
		
		totalItem := item.Subtotal + item.TaxAmount
		pdf.CellFormat(40, 8, currency.FormatIDR(totalItem), "1", 1, "R", false, 0, "")
	}

	// 6. Totals
	pdf.SetFont("Arial", "B", 10)
	// Empty cells to push totals to the right
	pdf.CellFormat(130, 8, "", "0", 0, "R", false, 0, "")
	pdf.CellFormat(20, 8, "Items:", "1", 0, "R", true, 0, "")
	pdf.CellFormat(40, 8, currency.FormatIDR(order.TotalAmount), "1", 1, "R", false, 0, "")

	if order.DiscountAmount > 0 {
		pdf.CellFormat(130, 8, "", "0", 0, "R", false, 0, "")
		pdf.CellFormat(20, 8, "Discount:", "1", 0, "R", true, 0, "")
		pdf.CellFormat(40, 8, "-"+currency.FormatIDR(order.DiscountAmount), "1", 1, "R", false, 0, "")
	}

	pdf.CellFormat(130, 8, "", "0", 0, "R", false, 0, "")
	pdf.CellFormat(20, 8, "Shipping:", "1", 0, "R", true, 0, "")
	pdf.CellFormat(40, 8, currency.FormatIDR(order.ShippingCost), "1", 1, "R", false, 0, "")

	if order.TotalTaxAmount > 0 {
		pdf.CellFormat(130, 8, "", "0", 0, "R", false, 0, "")
		pdf.CellFormat(20, 8, "Taxes:", "1", 0, "R", true, 0, "")
		pdf.CellFormat(40, 8, "+"+currency.FormatIDR(order.TotalTaxAmount), "1", 1, "R", false, 0, "")
	}

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(130, 10, "", "0", 0, "R", false, 0, "")
	pdf.CellFormat(20, 10, "Total:", "1", 0, "R", true, 0, "")
	pdf.CellFormat(40, 10, currency.FormatIDR(order.GrandTotal), "1", 1, "R", false, 0, "")

	// Footer
	pdf.SetY(-30)
	pdf.SetFont("Arial", "I", 8)
	pdf.CellFormat(0, 10, "Thank you for shopping with ZAZA!", "0", 0, "C", false, 0, "")
	
	// Write to buffer
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

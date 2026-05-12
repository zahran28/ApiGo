package pdf

import (
	"fmt"
	"strings"

	"zaza/internal/domain/entity"

	"github.com/johnfercher/maroto/pkg/color"
	"github.com/johnfercher/maroto/pkg/consts"
	"github.com/johnfercher/maroto/pkg/pdf"
	"github.com/johnfercher/maroto/pkg/props"
)

// GenerateShippingLabelPDF creates a thermal-optimized shipping label (A6 100x150mm).
func GenerateShippingLabelPDF(order *entity.Order) ([]byte, error) {
	// Use string "A6" as Maroto v1 might not have consts.A6 defined
	m := pdf.NewMaroto(consts.Portrait, "A6")
	m.SetPageMargins(4, 4, 4)

	generateOrderLabelContent(m, order)

	buf, err := m.Output()
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// GenerateBulkShippingLabelsPDF creates a combined PDF with multiple thermal labels.
func GenerateBulkShippingLabelsPDF(orders []*entity.Order) ([]byte, error) {
	m := pdf.NewMaroto(consts.Portrait, "A6")
	m.SetPageMargins(4, 4, 4)

	for i, order := range orders {
		if i > 0 {
			m.AddPage()
		}
		generateOrderLabelContent(m, order)
	}

	buf, err := m.Output()
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// generateOrderLabelContent contains the core logic for rendering a single order's shipping label.
func generateOrderLabelContent(m pdf.Maroto, order *entity.Order) {
	grayColor := color.Color{Red: 200, Green: 200, Blue: 200}

	// 1. Header (Logistics / Waybill)
	m.Row(12, func() {
		m.ColSpace(1)
		m.Col(5, func() {
			m.Text(strings.ToUpper(order.CourierCompany)+" - "+strings.ToUpper(order.CourierType), props.Text{
				Top:   4,
				Size:  12,
				Style: consts.Bold,
			})
		})
		m.Col(5, func() {
			m.Text("WAYBILL / RESI", props.Text{
				Top:   2,
				Size:  7,
				Style: consts.Normal,
				Align: consts.Right,
			})
			m.Text(order.WaybillID, props.Text{
				Top:   6,
				Size:  11,
				Style: consts.Bold,
				Align: consts.Right,
			})
		})
		m.ColSpace(1)
	})

	m.Line(0.5, props.Line{Color: grayColor})

	// 2. Barcode
	m.Row(18, func() {
		m.ColSpace(1)
		m.Col(10, func() {
			code := order.WaybillID
			if code == "" {
				code = order.OrderNumber
			}
			m.Barcode(code, props.Barcode{
				Center:  true,
				Percent: 95,
			})
		})
		m.ColSpace(1)
	})

	m.Line(0.5, props.Line{Color: grayColor})

	// 3. Sender Info
	m.Row(22, func() {
		m.Col(6, func() {
			m.Text("PENGIRIM:", props.Text{Size: 7, Style: consts.Bold})
			m.Text("ZAZA Store", props.Text{Top: 4, Size: 9, Style: consts.Bold})
			m.Text("08123456789", props.Text{Top: 9, Size: 7})
			m.Text("Gudang Zaza Utama, Jakarta", props.Text{Top: 13, Size: 7})
		})

		// 4. Recipient Info
		m.Col(6, func() {
			m.Text("PENERIMA:", props.Text{Size: 7, Style: consts.Bold})
			recipientName := order.Address.Recipient
			if recipientName == "" && order.User != nil {
				recipientName = order.User.Name
			}
			m.Text(recipientName, props.Text{Top: 4, Size: 9, Style: consts.Bold})
			m.Text(order.Address.Phone, props.Text{Top: 9, Size: 7})
			
			fullAddress := fmt.Sprintf("%s %s, %s, %s, %s %s", 
			order.Address.AddressLine1,
			order.Address.AddressLine2,
			order.Address.Subdistrict,
			order.Address.City,
			order.Address.Province,
			order.Address.PostalCode)
			
			m.Text(fullAddress, props.Text{Top: 13, Size: 7})
			
			if order.Address.Latitude != nil && order.Address.Longitude != nil {
				locationNote := fmt.Sprintf("GPS: %.6f,%.6f", *order.Address.Latitude, *order.Address.Longitude)
				m.Text(locationNote, props.Text{Top: 24, Size: 6, Style: consts.Italic})
			}
		})
	})

	m.Line(0.5, props.Line{Color: grayColor})

	// 5. Items Summary
	m.Row(4, func() {
		m.Col(12, func() {
			m.Text("DETAIL BARANG:", props.Text{Size: 7, Style: consts.Bold})
		})
	})

	var itemsSummary []string
	for _, it := range order.Items {
		itemsSummary = append(itemsSummary, fmt.Sprintf("%dx %s", it.Quantity, it.ProductName))
	}

	m.Row(14, func() {
		m.Col(12, func() {
			m.Text(strings.Join(itemsSummary, ", "), props.Text{Size: 7})
		})
	})

	m.Line(0.5, props.Line{Color: grayColor})

	// 6. Footer (Tracking Number)
	m.Row(10, func() {
		m.Col(12, func() {
			m.Text(fmt.Sprintf("Order ID: %s | Track: %s", order.OrderNumber, order.TrackingID), props.Text{
				Size:  8,
				Align: consts.Center,
			})
		})
	})
}

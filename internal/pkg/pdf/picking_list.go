package pdf

import (
	"fmt"
	"strings"
	"time"

	"zaza/internal/domain/entity"

	"github.com/johnfercher/maroto/pkg/color"
	"github.com/johnfercher/maroto/pkg/consts"
	"github.com/johnfercher/maroto/pkg/pdf"
	"github.com/johnfercher/maroto/pkg/props"
)

// GeneratePickingListPDF creates a PDF picking list for a single order.
// Contains: Order ID, SKU list with quantity, recipient info, and assigned staff.
func GeneratePickingListPDF(order *entity.Order, assignedStaffName string) ([]byte, error) {
	m := pdf.NewMaroto(consts.Portrait, consts.A4)
	m.SetPageMargins(10, 10, 10)

	generatePickingContent(m, order, assignedStaffName)

	buf, err := m.Output()
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// GenerateBulkPickingListPDF creates a PDF containing multiple picking lists.
func GenerateBulkPickingListPDF(orders []entity.Order) ([]byte, error) {
	m := pdf.NewMaroto(consts.Portrait, consts.A4)
	m.SetPageMargins(10, 10, 10)

	for i, order := range orders {
		if i > 0 {
			m.AddPage()
		}
		staffName := "Unassigned"
		if order.PickingStaffUser != nil {
			staffName = order.PickingStaffUser.Name
		} else if order.PickingStaffID != nil {
			staffName = fmt.Sprintf("Staff #%d", *order.PickingStaffID)
		}
		generatePickingContent(m, &order, staffName)
	}

	buf, err := m.Output()
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func generatePickingContent(m pdf.Maroto, order *entity.Order, staffName string) {
	grayColor := color.Color{Red: 200, Green: 200, Blue: 200}
	headerBG := color.Color{Red: 40, Green: 40, Blue: 40}
	headerText := color.Color{Red: 255, Green: 255, Blue: 255}

	// 1. Title
	m.Row(14, func() {
		m.Col(8, func() {
			m.Text("PICKING LIST", props.Text{
				Size:  18,
				Style: consts.Bold,
				Top:   3,
			})
		})
		m.Col(4, func() {
			m.Text("ZAZA Store", props.Text{
				Size:  10,
				Style: consts.Bold,
				Top:   3,
				Align: consts.Right,
			})
			m.Text(time.Now().Format("02 Jan 2006 15:04"), props.Text{
				Size:  8,
				Top:   8,
				Align: consts.Right,
			})
		})
	})

	m.Line(1, props.Line{Color: grayColor})

	// 2. Order Info
	m.Row(20, func() {
		m.Col(6, func() {
			m.Text(fmt.Sprintf("Order ID: #%d", order.ID), props.Text{
				Size: 10, Style: consts.Bold, Top: 2,
			})
			m.Text(fmt.Sprintf("Order Number: %s", order.OrderNumber), props.Text{
				Size: 9, Top: 7,
			})
			if order.WaybillID != "" {
				m.Text(fmt.Sprintf("Resi: %s", order.WaybillID), props.Text{
					Size: 9, Top: 12,
				})
			}
		})
		m.Col(6, func() {
			m.Text(fmt.Sprintf("Staff Gudang: %s", staffName), props.Text{
				Size: 10, Style: consts.Bold, Top: 2, Align: consts.Right,
			})
			recipientName := ""
			if order.Address != nil {
				recipientName = order.Address.Recipient
			}
			m.Text(fmt.Sprintf("Penerima: %s", recipientName), props.Text{
				Size: 9, Top: 7, Align: consts.Right,
			})
		})
	})

	m.Line(0.5, props.Line{Color: grayColor})

	// 3. Table Header
	m.Row(8, func() {
		m.Col(1, func() {
			m.Text("No", props.Text{Size: 8, Style: consts.Bold, Top: 2, Color: headerText})
		})
		m.Col(5, func() {
			m.Text("Nama Produk", props.Text{Size: 8, Style: consts.Bold, Top: 2, Color: headerText})
		})
		m.Col(2, func() {
			m.Text("SKU/ID", props.Text{Size: 8, Style: consts.Bold, Top: 2, Color: headerText})
		})
		m.Col(1, func() {
			m.Text("Qty", props.Text{Size: 8, Style: consts.Bold, Top: 2, Align: consts.Center, Color: headerText})
		})
		m.Col(1, func() {
			m.Text("Size", props.Text{Size: 8, Style: consts.Bold, Top: 2, Align: consts.Center, Color: headerText})
		})
		m.Col(2, func() {
			m.Text("Checked", props.Text{Size: 8, Style: consts.Bold, Top: 2, Align: consts.Center, Color: headerText})
		})
	})
	_ = headerBG // Use if maroto supports row bg

	// 4. Items
	for i, item := range order.Items {
		m.Row(8, func() {
			m.Col(1, func() {
				m.Text(fmt.Sprintf("%d", i+1), props.Text{Size: 8, Top: 2})
			})
			m.Col(5, func() {
				m.Text(item.ProductName, props.Text{Size: 8, Top: 2})
			})
			m.Col(2, func() {
				// Truncate product ID for display
				sku := item.ProductID
				if len(sku) > 8 {
					sku = sku[:8] + "..."
				}
				m.Text(sku, props.Text{Size: 7, Top: 2})
			})
			m.Col(1, func() {
				m.Text(fmt.Sprintf("%d", item.Quantity), props.Text{Size: 8, Top: 2, Align: consts.Center})
			})
			m.Col(1, func() {
				size := item.Size
				if size == "" {
					size = "-"
				}
				m.Text(size, props.Text{Size: 8, Top: 2, Align: consts.Center})
			})
			m.Col(2, func() {
				m.Text("☐", props.Text{Size: 12, Top: 1, Align: consts.Center})
			})
		})
	}

	m.Line(0.5, props.Line{Color: grayColor})

	// 5. Recipient Address
	if order.Address != nil {
		m.Row(4, func() {
			m.Col(12, func() {
				m.Text("ALAMAT PENGIRIMAN:", props.Text{Size: 8, Style: consts.Bold, Top: 2})
			})
		})
		fullAddress := fmt.Sprintf("%s %s, %s, %s, %s %s",
			order.Address.AddressLine1,
			order.Address.AddressLine2,
			order.Address.Subdistrict,
			order.Address.City,
			order.Address.Province,
			order.Address.PostalCode)
		m.Row(10, func() {
			m.Col(12, func() {
				m.Text(strings.TrimSpace(fullAddress), props.Text{Size: 8, Top: 1})
			})
		})
	}

	// 6. Signature Section
	m.Row(30, func() {
		m.Col(6, func() {
			m.Text("Diambil oleh:", props.Text{Size: 8, Top: 10})
			m.Text("____________________", props.Text{Size: 8, Top: 22})
			m.Text("Tanda tangan", props.Text{Size: 7, Top: 26, Style: consts.Italic})
		})
		m.Col(6, func() {
			m.Text("Diverifikasi oleh:", props.Text{Size: 8, Top: 10, Align: consts.Right})
			m.Text("____________________", props.Text{Size: 8, Top: 22, Align: consts.Right})
			m.Text("Tanda tangan", props.Text{Size: 7, Top: 26, Style: consts.Italic, Align: consts.Right})
		})
	})
}

package entity

import "time"

// SalesReport represents aggregated sales data per day
type SalesReport struct {
	Date        time.Time `json:"date"`
	TotalOrders int64     `json:"total_orders"`
	TotalSales  float64   `json:"total_sales"`
}

// StockReport represents stock status summary
type StockReport struct {
	TotalProducts   int `json:"total_products"`
	InStock         int `json:"in_stock"`
	LowStock        int `json:"low_stock"`
	OutOfStock      int `json:"out_of_stock"`
}

package logistics

import "context"

// RateRequest represents the data required to request shipping rates
type RateRequest struct {
	OriginAreaID      string       `json:"origin_area_id"`
	DestinationAreaID string       `json:"destination_area_id"`
	OriginPostal      string       `json:"origin_postal"`
	DestinationPostal string       `json:"destination_postal"`
	Couriers          string       `json:"couriers"` // e.g. "jne,sicepat,biteship"
	Items             []ItemDetail `json:"items"`
}

// ItemDetail represents items inside a shipment
type ItemDetail struct {
	Name        string  `json:"name"`
	Description string  `json:"description"` // Required for International
	Value       float64 `json:"value"`
	Weight      float64 `json:"weight"` // in grams
	Quantity    int     `json:"quantity"`
	Length      float64 `json:"length"` // in cm
	Width       float64 `json:"width"`  // in cm
	Height      float64 `json:"height"` // in cm
}

// RateResponse represents a single courier rate
type RateResponse struct {
	CourierName string  `json:"courier_name"`
	ServiceName string  `json:"service_name"`
	ServiceCode string  `json:"service_code"`
	Price       float64 `json:"price"`
	Duration    string  `json:"duration"` // e.g. "1-2 days"
}

// Area represents a searchable geographic area for accurate shipping
type Area struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ProvinceID    string `json:"province_id"`
	Province      string `json:"province"`
	CityID        string `json:"city_id"`
	City          string `json:"city"`
	SubdistrictID string `json:"subdistrict_id"`
	Subdistrict   string `json:"subdistrict"`
	Postal        string `json:"postal_code"`
}

// CreateOrderRequest contains all data to book a shipment with a logistics provider.
type CreateOrderRequest struct {
	ShipperName       string       `json:"shipper_contact_name"`
	ShipperPhone      string       `json:"shipper_contact_phone"`
	ShipperEmail      string       `json:"shipper_contact_email"`
	OriginAddress     string       `json:"origin_address"`
	OriginPostal      string       `json:"origin_postal_code"`
	OriginAreaID      string       `json:"origin_area_id"`
	OriginLatitude    float64      `json:"origin_latitude"`
	OriginLongitude   float64      `json:"origin_longitude"`
	DestName          string       `json:"destination_contact_name"`
	DestPhone         string       `json:"destination_contact_phone"`
	DestEmail         string       `json:"destination_contact_email"`
	DestAddress       string       `json:"destination_address"`
	DestPostal        string       `json:"destination_postal_code"`
	DestAreaID        string       `json:"destination_area_id"`
	DestLatitude      *float64     `json:"destination_latitude"`
	DestLongitude     *float64     `json:"destination_longitude"`
	CourierCompany    string       `json:"courier_company"`
	CourierType       string       `json:"courier_type"`
	DeliveryType      string       `json:"delivery_type"` // "now" or "later"
	OrderNote         string       `json:"order_note"`
	ReferenceID       string       `json:"reference_id"` // our internal order ID
	Items             []ItemDetail `json:"items"`
}

// CreateOrderResponse is what we get back from the logistics provider.
type CreateOrderResponse struct {
	BiteshipOrderID string `json:"biteship_order_id"`
	TrackingID      string `json:"tracking_id"`
	WaybillID       string `json:"waybill_id"`
	CourierCompany  string `json:"courier_company"`
	Status          string `json:"status"`
	Price           float64 `json:"price"`
}

// TrackingResponse represents shipment tracking information.
type TrackingResponse struct {
	Status     string `json:"status"`
	Courier    string `json:"courier"`
	WaybillID  string `json:"waybill_id"`
	UpdatedAt  string `json:"updated_at"`
}

// Gateway defines the interface for interacting with any logistics provider (Biteship, JNE, SiCepat, DHL, Pos Indonesia, dll).
type Gateway interface {
	SearchAreas(ctx context.Context, keyword string, countries ...string) ([]Area, error)
	// GetAreaByID fetches a specific area by its exact ID from the logistics API.
	GetAreaByID(ctx context.Context, id string) (*Area, error)
	// GetRates returns shipping rates given an origin, destination, and item requirements.
	// Can be extended to include `DestinationCountry` and `CustomsValue` for International Shipping.
	GetRates(ctx context.Context, req RateRequest) ([]RateResponse, error)
	// CreateOrder books a shipment with the logistics provider.
	CreateOrder(ctx context.Context, req CreateOrderRequest) (*CreateOrderResponse, error)
	// TrackShipment fetches tracking info for a shipment.
	TrackShipment(ctx context.Context, trackingID string) (*TrackingResponse, error)
	// (Placeholder interfaces for remaining logistics functions)
	// ...
}

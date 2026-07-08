package models

type CarInfo struct {
	Title        string   `json:"title"`
	PriceYuan    int      `json:"price_yuan"`
	MileageKm    int      `json:"mileage_km"`
	FirstReg     string   `json:"first_reg"`
	FuelType     string   `json:"fuel_type"`
	Transmission string   `json:"transmission"`
	Color        string   `json:"color"`
	City         string   `json:"city"`
	Engine       string   `json:"engine"`
	Horsepower   string   `json:"horsepower,omitempty"`
	Images       []string `json:"images"`
	URL          string   `json:"url"`
}

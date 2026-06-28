package models

type CarInfo struct {
	Title        string `json:"title"`        // полное название
	PriceYuan    int    `json:"price_yuan"`   // цена в юанях
	MileageKm    int    `json:"mileage_km"`   // пробег в км
	FirstReg     string `json:"first_reg"`    // дата регистрации (год-месяц)
	FuelType     string `json:"fuel_type"`    // тип топлива
	Transmission string `json:"transmission"` // КПП
	Color        string `json:"color"`        // цвет
	City         string `json:"city"`         // город
	Engine       string `json:"engine"`       // объём двигателя
	URL          string `json:"url"`
}

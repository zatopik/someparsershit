package translator

var fuelDict = map[string]string{
	"汽油":   "Бензин",
	"柴油":   "Дизель",
	"纯电动":  "Электро",
	"油电混合": "Гибрид",
	"插电混合": "Plug-in гибрид",
	"95号":  "Бензин АИ-95",
	"92号":  "Бензин АИ-92",
}

var gearboxDict = map[string]string{
	"自动":   "Автомат",
	"手动":   "Механика",
	"手自一体": "Автомат (типтроник)",
	"双离合":  "Робот (DCT)",
	"无级变速": "Вариатор (CVT)",
}

var colorDict = map[string]string{
	"白色": "Белый",
	"黑色": "Чёрный",
	"红色": "Красный",
	"蓝色": "Синий",
	"银色": "Серебристый",
	"灰色": "Серый",
	"棕色": "Коричневый",
}

func TranslateCarValue(category string, chineseValue string) string {
	switch category {
	case "fuel":
		if v, ok := fuelDict[chineseValue]; ok {
			return v
		}
	case "gearbox":
		if v, ok := gearboxDict[chineseValue]; ok {
			return v
		}
	case "color":
		if v, ok := colorDict[chineseValue]; ok {
			return v
		}
	}
	return ""
}

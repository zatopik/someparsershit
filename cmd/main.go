package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	"che168-parser/internal/models"
	"che168-parser/internal/parser"
	"che168-parser/internal/scraper"
	"che168-parser/internal/translator"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Укажите URL объявления или путь к сохранённому HTML-файлу")
	}
	input := os.Args[1]

	var innerText string
	if strings.HasPrefix(input, "http") {
		ctx := context.Background()
		var err error
		innerText, err = scraper.FetchPage(ctx, input)
		if err != nil {
			log.Fatalf("Ошибка загрузки: %v", err)
		}
	} else {
		htmlBytes, err := os.ReadFile(input)
		if err != nil {
			log.Fatalf("Не удалось прочитать файл: %v", err)
		}
		innerText = extractInnerText(string(htmlBytes))
		fmt.Println("Текст извлечён из файла, длина:", len(innerText))
	}

	car, err := parser.ParseFromInnerText(innerText)
	if err != nil {
		log.Fatalf("Парсинг не удался: %v", err)
	}

	car.URL = input
	translateCar(car)
	printCar(car)
}

func extractInnerText(html string) string {
	reScript := regexp.MustCompile(`(?s)<script[^>]*>.*?</script>`)
	reStyle := regexp.MustCompile(`(?s)<style[^>]*>.*?</style>`)
	cleaned := reScript.ReplaceAllString(html, "")
	cleaned = reStyle.ReplaceAllString(cleaned, "")
	reTags := regexp.MustCompile(`<[^>]+>`)
	text := reTags.ReplaceAllString(cleaned, " ")
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

func translateCar(car *models.CarInfo) {
	// Топливо
	origFuel := car.FuelType
	car.FuelType = tryTranslate("fuel", car.FuelType)
	if car.FuelType == origFuel && containsChinese(car.FuelType) {
		if t, err := translator.TranslateToRussian(car.FuelType); err == nil {
			car.FuelType = t
		}
	}

	// Коробка
	origGearbox := car.Transmission
	car.Transmission = cleanAndTranslateGearbox(car.Transmission)
	if car.Transmission == origGearbox && containsChinese(car.Transmission) {
		if t, err := translator.TranslateToRussian(car.Transmission); err == nil {
			car.Transmission = t
		}
	}

	// Цвет
	origColor := car.Color
	car.Color = tryTranslate("color", car.Color)
	if car.Color == origColor && containsChinese(car.Color) {
		if t, err := translator.TranslateToRussian(car.Color); err == nil {
			car.Color = t
		}
	}

	// Название – замена марки и перевод комплектации
	car.Title = replaceBrand(car.Title)
	if containsChinese(car.Title) {
		if t, err := translator.TranslateToRussian(car.Title); err == nil {
			car.Title = t
		}
	}

	// Город
	if containsChinese(car.City) {
		if t, err := translator.TranslateToRussian(car.City); err == nil {
			car.City = t
		}
	}
}

func tryTranslate(cat, val string) string {
	if t := translator.TranslateCarValue(cat, val); t != "" {
		return t
	}
	return val
}

func cleanAndTranslateGearbox(raw string) string {
	cleaned := regexp.MustCompile(`^\d+挡\s*`).ReplaceAllString(raw, "")
	if t := translator.TranslateCarValue("gearbox", cleaned); t != "" {
		return t
	}
	return cleaned
}

func containsChinese(s string) bool {
	for _, r := range s {
		if r >= 0x4e00 && r <= 0x9fff {
			return true
		}
	}
	return false
}

func replaceBrand(title string) string {
	title = strings.ReplaceAll(title, "二手", "")
	// Убираем возможные артефакты типа "BMW BMW" (на всякий случай)
	title = cleanDuplicateBrands(title)
	brands := map[string]string{
		"宝马":  "BMW ",
		"奔驰":  "Mercedes-Benz ",
		"奥迪":  "Audi ",
		"大众":  "Volkswagen ",
		"丰田":  "Toyota ",
		"本田":  "Honda ",
		"日产":  "Nissan ",
		"别克":  "Buick ",
		"福特":  "Ford ",
		"雪佛兰": "Chevrolet ",
		"现代":  "Hyundai ",
		"起亚":  "Kia ",
		"比亚迪": "BYD ",
	}
	for ch, en := range brands {
		if strings.Contains(title, ch) {
			title = strings.ReplaceAll(title, ch, en)
			break
		}
	}
	return title
}

// cleanDuplicateBrands (используется и в main, дублируем для автономности)
func cleanDuplicateBrands(s string) string {
	brands := []string{"宝马", "奔驰", "奥迪", "大众", "丰田", "本田", "日产", "别克", "福特", "雪佛兰", "现代", "起亚", "比亚迪"}
	for _, b := range brands {
		double := regexp.MustCompile(b + `\S*\s*` + b)
		if double.MatchString(s) {
			s = double.ReplaceAllString(s, b)
		}
	}
	return strings.TrimSpace(s)
}

func printCar(c *models.CarInfo) {
	fmt.Println("\n=== Информация об автомобиле ===")
	fmt.Printf("Модель: %s\n", c.Title)
	fmt.Printf("Цена: %d ¥\n", c.PriceYuan)
	fmt.Printf("Пробег: %d км\n", c.MileageKm)
	fmt.Printf("Дата регистрации: %s\n", c.FirstReg)
	fmt.Printf("Топливо: %s\n", c.FuelType)
	fmt.Printf("Коробка: %s\n", c.Transmission)
	fmt.Printf("Цвет: %s\n", c.Color)
	fmt.Printf("Город: %s\n", c.City)
	fmt.Printf("Двигатель: %s\n", c.Engine)
	fmt.Printf("Ссылка: %s\n", c.URL)
}

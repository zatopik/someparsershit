package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"

	"che168-parser/internal/models"
	"che168-parser/internal/parser"
	"che168-parser/internal/scraper"
	"che168-parser/internal/translator"
)

//go:embed api/openapi.yaml
var openapiSpec []byte

const scalarHTML = `<!DOCTYPE html>
<html>
<head>
    <title>Парсер che168.com - API Docs</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
</head>
<body>
    <script
        id="api-reference"
        data-url="/openapi.yaml"
        data-configuration='{"theme": "default"}'
    ></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
</body>
</html>`

var sem = make(chan struct{}, 2)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-yaml")
		w.Write(openapiSpec)
	})

	http.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(scalarHTML))
	})

	http.HandleFunc("/parse", handleParse)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Printf("API server started on :%s", port)
	log.Printf("Docs available at http://localhost:%s/docs", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleParse(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, `{"error":"missing 'url' parameter"}`, http.StatusBadRequest)
		return
	}

	sem <- struct{}{}
	defer func() { <-sem }()

	ctx := context.Background()
	pageData, err := scraper.FetchPage(ctx, url)
	if err != nil {
		http.Error(w, `{"error":"failed to fetch page: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	car, err := parser.ParseFromPageData(pageData)
	if err != nil {
		http.Error(w, `{"error":"failed to parse: `+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	car.URL = url
	translateCar(car)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(car)
}
func translateCar(car *models.CarInfo) {
	car.FuelType = tryTranslate("fuel", car.FuelType)
	car.Transmission = cleanAndTranslateGearbox(car.Transmission)
	car.Color = tryTranslate("color", car.Color)
	car.Title = replaceBrand(car.Title)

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

func replaceBrand(title string) string {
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
			title = strings.Replace(title, ch, en, 1)
			break
		}
	}
	return title
}

func containsChinese(s string) bool {
	for _, r := range s {
		if r >= 0x4e00 && r <= 0x9fff {
			return true
		}
	}
	return false
}

package parser

import (
	"che168-parser/internal/scraper"
	"log"
	"regexp"
	"strconv"
	"strings"

	"che168-parser/internal/models"

	"github.com/PuerkitoBio/goquery"
)

var (
	// Цена
	rePrice = regexp.MustCompile(`[¥￥]\s*([\d.]+)\s*万`)
	// Компактная строка старого формата: "6万公里／2021-01／苏州"
	reCompact = regexp.MustCompile(`(\d+)万公里[／/](\d{4}-\d{2})[／/](\S+)`)
	// Отдельные ключи
	reFirstReg = regexp.MustCompile(`上牌时间\s*(\d{4})年(\d{2})月`)
	reMileage  = regexp.MustCompile(`表显里程\s*([\d.]+)万公里`)
	reColor    = regexp.MustCompile(`车身颜色[\s:：]*([^\n]+)`)
	reFuel     = regexp.MustCompile(`燃油标号[\s:：]*([^\n]+)`)
	reCity     = regexp.MustCompile(`(?:车辆)?所\s*在\s*地[\s:：]*([^\n]+)`)
	// Сводка "挡位 / 排量" и таблица "车辆档案"
	reGearDispl = regexp.MustCompile(`挡位\s*/\s*排量\s*\n\s*([^\n]+)\s*/\s*([^\n]+)`)
	reGearbox   = regexp.MustCompile(`变\s*速\s*箱[\s:：]*([^\n]+)`)
	reEngine    = regexp.MustCompile(`发\s*动\s*机[\s:：]*([^\n]+)`)
	reDispl     = regexp.MustCompile(`排\s*量[\s:：]*([^\n]+)`)
	// Мощность в л.с.
	reHP = regexp.MustCompile(`(\d+)马力`)
	// Название: первая попытка – между "订阅降价通知" и "新上架"
	reTitleClean = regexp.MustCompile(`订阅降价通知\s*\n\s*([^\n]+)\s*\n\s*新上架`)
	// Запасной вариант: марка + модель с годом
	reTitleLine = regexp.MustCompile(`((?:宝马|奔驰|奥迪|大众|丰田|本田|日产|别克|福特|雪佛兰|现代|起亚|比亚迪)\S*\s*\d{4}款\s*\S+)`)
)

func ParseFromInnerText(text string) (*models.CarInfo, error) {
	car := &models.CarInfo{}

	// 1. Название: сначала чистый вариант между "订阅降价通知" и "新上架"
	title := ""
	if m := reTitleClean.FindStringSubmatch(text); len(m) > 1 {
		title = strings.TrimSpace(m[1])
	}
	// Запасной вариант – старая регулярка
	if title == "" {
		if m := reTitleLine.FindStringSubmatch(text); len(m) > 1 {
			title = strings.TrimSpace(m[1])
		}
	}
	// Если всё ещё нет – строка перед "详情参数配置"
	if title == "" {
		lines := strings.Split(text, "\n")
		for i, line := range lines {
			if strings.Contains(line, "详情参数配置") {
				for j := i - 1; j >= 0; j-- {
					trimmed := strings.TrimSpace(lines[j])
					if trimmed != "" && !strings.HasPrefix(trimmed, "￥") {
						title = trimmed
						break
					}
				}
				break
			}
		}
	}
	// Удаляем возможные дубликаты марок (например, "宝马3系宝马3系" -> "宝马3系")
	title = cleanDuplicateBrands(title)
	car.Title = title

	// 2. Пробег, дата, город
	if m := reCompact.FindStringSubmatch(text); len(m) > 3 {
		km, _ := strconv.Atoi(m[1])
		car.MileageKm = km * 10000
		car.FirstReg = m[2]
		car.City = m[3]
	} else {
		if m := reFirstReg.FindStringSubmatch(text); len(m) > 2 {
			car.FirstReg = m[1] + "-" + m[2]
		}
		if m := reMileage.FindStringSubmatch(text); len(m) > 1 {
			km, _ := strconv.ParseFloat(m[1], 64)
			car.MileageKm = int(km * 10000)
		}
		if m := reCity.FindStringSubmatch(text); len(m) > 1 {
			car.City = strings.TrimSpace(m[1])
		}
	}

	// 3. Цена
	if m := rePrice.FindStringSubmatch(text); len(m) > 1 {
		price, _ := strconv.ParseFloat(m[1], 64)
		car.PriceYuan = int(price * 10000)
	}

	// 4. Коробка и двигатель – приоритет точным полям "发动机" и "变速箱"
	if m := reEngine.FindStringSubmatch(text); len(m) > 1 {
		car.Engine = strings.TrimSpace(m[1])
	} else if m := reGearDispl.FindStringSubmatch(text); len(m) > 2 {
		// если нет "发动机", берём объём из "挡位 / 排量"
		car.Engine = strings.TrimSpace(m[2])
	} else if m := reDispl.FindStringSubmatch(text); len(m) > 1 {
		car.Engine = strings.TrimSpace(m[1])
	}

	if m := reGearbox.FindStringSubmatch(text); len(m) > 1 {
		car.Transmission = strings.TrimSpace(m[1])
	} else if m := reGearDispl.FindStringSubmatch(text); len(m) > 1 {
		car.Transmission = strings.TrimSpace(m[1])
	}

	// Добавляем мощность, если её ещё нет в строке двигателя
	if !reHP.MatchString(car.Engine) {
		if hpMatch := reHP.FindStringSubmatch(text); len(hpMatch) > 1 {
			car.Engine = strings.TrimSpace(car.Engine + " (" + hpMatch[1] + " л.с.)")
		}
	}

	// 5. Цвет, топливо
	if m := reColor.FindStringSubmatch(text); len(m) > 1 {
		car.Color = strings.TrimSpace(m[1])
	}
	if m := reFuel.FindStringSubmatch(text); len(m) > 1 {
		car.FuelType = strings.TrimSpace(m[1])
	}

	return car, nil
}
func ParseFromPageData(data *scraper.PageData) (*models.CarInfo, error) {
	car, err := ParseFromInnerText(data.InnerText)
	if err != nil {
		return nil, err
	}
	car.Images = extractImages(data.HTML)
	return car, nil
}
func extractImages(html string) []string {
	var images []string
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Println("extractImages: failed to parse HTML:", err)
		return images
	}

	// Селекторы галереи (типичные для che168)
	gallerySelectors := []string{
		".car-pic img",
		".pic-list img",
		".img-list img",
		".gallery img",
		".swiper-slide img",
		".carousel img",
		".slide img",
	}

	seen := make(map[string]bool)
	for _, sel := range gallerySelectors {
		doc.Find(sel).Each(func(i int, s *goquery.Selection) {
			src, _ := s.Attr("data-src")
			if src == "" {
				src, _ = s.Attr("src")
			}
			if src == "" || strings.Contains(src, "icon") || strings.Contains(src, "logo") || strings.Contains(src, "button") {
				return
			}
			if strings.HasPrefix(src, "//") {
				src = "https:" + src
			}
			if !strings.HasPrefix(src, "http") || (!strings.Contains(src, "autoimg.cn") && !strings.Contains(src, "2sc") && !strings.Contains(src, "escimg")) {
				return
			}
			if !seen[src] {
				seen[src] = true
				images = append(images, src)
			}
		})
		if len(images) > 0 {
			break // нашли в галерее, дальше не ищем
		}
	}

	// Запасной вариант: все img с фильтрацией
	if len(images) == 0 {
		doc.Find("img").Each(func(i int, s *goquery.Selection) {
			src, _ := s.Attr("data-src")
			if src == "" {
				src, _ = s.Attr("src")
			}
			if src == "" || strings.Contains(src, "icon") || strings.Contains(src, "logo") || strings.Contains(src, "button") {
				return
			}
			if strings.HasPrefix(src, "//") {
				src = "https:" + src
			}
			if !strings.HasPrefix(src, "http") || (!strings.Contains(src, "autoimg.cn") && !strings.Contains(src, "2sc") && !strings.Contains(src, "escimg")) {
				return
			}
			if !seen[src] {
				seen[src] = true
				images = append(images, src)
			}
		})
	}

	log.Printf("extractImages: found %d images", len(images))
	return images
}

// cleanDuplicateBrands убирает повторяющиеся названия марок
func cleanDuplicateBrands(s string) string {
	brands := []string{"宝马", "奔驰", "奥迪", "大众", "丰田", "本田", "日产", "别克", "福特", "雪佛兰", "现代", "起亚", "比亚迪"}
	for _, b := range brands {
		// Удаляем повтор вида "品牌модель品牌модель"
		double := regexp.MustCompile(b + `\S*\s*` + b)
		if double.MatchString(s) {
			s = double.ReplaceAllString(s, b)
		}
	}
	return strings.TrimSpace(s)
}

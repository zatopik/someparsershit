package scraper

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

func FetchPage(ctx context.Context, url string) (innerText string, err error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.UserAgent(userAgent),
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("lang", "zh-CN"),
		chromedp.Flag("blink-settings", "imagesEnabled=false"),
	)
	allocCtx, cancel := chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()

	ctx, cancel = chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	fmt.Println("Загружаем страницу...")
	err = chromedp.Run(ctx,
		chromedp.Navigate(url),
		// Ждём 8 секунд, чтобы скрипты загрузили данные
		chromedp.Sleep(8*time.Second),
		// Останавливаем дальнейшую загрузку, чтобы не висеть
		chromedp.Stop(),
		// Извлекаем текст
		chromedp.Evaluate(`document.body ? document.body.innerText : ""`, &innerText),
	)
	if err != nil {
		return "", fmt.Errorf("chromedp error: %w", err)
	}
	fmt.Println("Текст извлечён, длина:", len(innerText))
	return innerText, nil
}

package scraper

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

type PageData struct {
	InnerText string
	HTML      string
	JSONData  string
}

func FetchPage(ctx context.Context, url string) (*PageData, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.UserAgent(userAgent),
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("lang", "zh-CN"),
		chromedp.Flag("blink-settings", "imagesEnabled=false"), // картинки не грузим для скорости
	)
	allocCtx, cancel := chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()

	ctx, cancel = chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var (
		innerText string
		html      string
		jsonData  string
	)

	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitVisible(`body`, chromedp.ByQuery),
		chromedp.Sleep(3*time.Second),
		chromedp.Evaluate(`document.body.innerText`, &innerText),
		chromedp.OuterHTML("html", &html),
		chromedp.Evaluate(`window.__NUXT__ ? JSON.stringify(window.__NUXT__) : null`, &jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("chromedp run: %w", err)
	}

	return &PageData{
		InnerText: innerText,
		HTML:      html,
		JSONData:  jsonData,
	}, nil
}

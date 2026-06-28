package translator

import (
	"github.com/bregydoc/gtranslate"
)

func TranslateToRussian(text string) (string, error) {
	return gtranslate.TranslateWithParams(
		text,
		gtranslate.TranslationParams{
			From: "zh-CN",
			To:   "ru",
		},
	)
}

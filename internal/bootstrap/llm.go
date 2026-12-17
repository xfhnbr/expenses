package bootstrap

import (
	"github.com/xfhnbr/expenses/config"
	"github.com/xfhnbr/expenses/internal/llm"
)

func InitGigaChat(cfg *config.Config) *llm.GigaChat {
	return llm.NewGigaChat(cfg.Gigachat.ClientSecret, cfg.Gigachat.AuthURL, cfg.Gigachat.APIURL)
}

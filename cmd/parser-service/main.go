package main

import (
	"fmt"
	"os"

	"github.com/xfhnbr/expenses/config"
	"github.com/xfhnbr/expenses/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	cache := bootstrap.InitCache(cfg)
	coreClient := bootstrap.InitCoreClient(cfg)
	llmClient := bootstrap.InitGigaChat(cfg)
	parserService := bootstrap.InitParserService(cache, coreClient, llmClient, cfg)
	parserAPI := bootstrap.InitParserServiceAPI(parserService)

	bootstrap.AppRunParser(*parserAPI)
}

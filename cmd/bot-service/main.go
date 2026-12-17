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

	parserClient := bootstrap.InitParserClient(cfg)
	coreClient := bootstrap.InitCoreClient(cfg)
	producer := bootstrap.InitSpendingProducer(cfg)
	botService := bootstrap.InitBotService(parserClient, coreClient, producer, cfg)
	botAPI := bootstrap.InitBotServiceAPI(botService)

	bootstrap.AppRunBot(*botAPI)
}

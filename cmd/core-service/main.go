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

	coreStorage := bootstrap.InitPGStorage(cfg)
	coreService := bootstrap.InitCoreService(coreStorage, cfg)
	spendingProcessor := bootstrap.InitSpendingProcessor(coreService)
	spendingCreatedConsumer := bootstrap.InitSpendingCreatedConsumer(cfg, spendingProcessor)
	coreAPI := bootstrap.InitCoreServiceAPI(coreService)

	bootstrap.AppRunCore(*coreAPI, spendingCreatedConsumer)
}

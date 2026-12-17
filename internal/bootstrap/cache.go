package bootstrap

import (
	"fmt"
	"log"

	"github.com/xfhnbr/expenses/config"
	"github.com/xfhnbr/expenses/internal/storage/cache"
)

func InitCache(cfg *config.Config) *cache.Cache {
	addr := fmt.Sprintf("%v:%v", cfg.Redis.Host, cfg.Redis.Port)
	storage, err := cache.NewCache(addr)
	if err != nil {
		log.Panicf("ошибка инициализации Redis, %v", err)
	}
	return storage
}

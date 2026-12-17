package bootstrap

import (
	"context"
	"log"

	"github.com/xfhnbr/expenses/config"
	"github.com/xfhnbr/expenses/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.ShardedStorage {
	shards := make([]pgstorage.Shard, 0, len(cfg.Database.Shards))
	for _, s := range cfg.Database.Shards {
		shards = append(shards, pgstorage.Shard{
			ConnString: s.ConnString,
			Buckets:    s.Buckets,
		})
	}
	storage, err := pgstorage.NewShardedStorage(context.Background(), shards)
	if err != nil {
		log.Panicf("ошибка инициализации БД, %v", err)
	}
	return storage
}

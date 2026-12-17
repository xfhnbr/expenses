package bootstrap

import (
	"context"

	"github.com/xfhnbr/expenses/config"
	"github.com/xfhnbr/expenses/internal/services/coreService"
	"github.com/xfhnbr/expenses/internal/storage/pgstorage"
)

func InitCoreService(storage *pgstorage.ShardedStorage, cfg *config.Config) *coreService.CoreService {
	return coreService.NewCoreService(context.Background(), storage,
		cfg.Limits.MinNameLen, cfg.Limits.MaxNameLen, cfg.Limits.MinSum, cfg.Limits.MaxSum)
}

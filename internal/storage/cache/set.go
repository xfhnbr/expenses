package cache

import (
	"context"
	"time"

	"github.com/pkg/errors"
)

func (c *Cache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	err := c.db.Set(ctx, key, value, ttl).Err()
	if err != nil {
		return errors.Wrap(err, "ошибка при записи в Redis")
	}
	return nil
}

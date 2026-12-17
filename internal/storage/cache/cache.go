package cache

import (
	"context"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

var ErrNotFound = errors.New("not found")

type Cache struct {
	db *redis.Client
}

func NewCache(addr string) (*Cache, error) {
	db := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	err := db.Ping(context.Background()).Err()
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к Redis")
	}
	return &Cache{
		db: db,
	}, nil
}

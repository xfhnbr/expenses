package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type Shard struct {
	ConnString string
	Buckets    []int
}

type ShardedStorage struct {
	buckets []*pgxpool.Pool
}

func NewShardedStorage(ctx context.Context, shards []Shard) (*ShardedStorage, error) {
	bucketCount := 0
	for _, s := range shards {
		bucketCount += len(s.Buckets)
	}

	buckets := make([]*pgxpool.Pool, bucketCount)
	for _, s := range shards {
		db, err := pgxpool.New(ctx, s.ConnString)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка подключения")
		}
		for _, b := range s.Buckets {
			buckets[b] = db
		}
	}

	st := &ShardedStorage{buckets: buckets}
	if err := st.initTables(ctx); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *ShardedStorage) bucketAndPool(userID int64) (int, *pgxpool.Pool) {
	b := int(userID % int64(len(s.buckets)))
	return b, s.buckets[b]
}

func tableIn(bucket int, table string) string {
	return fmt.Sprintf("shard_%d", bucket) + "." + table
}

func (s *ShardedStorage) initTables(ctx context.Context) error {
	for b, pool := range s.buckets {
		schema := fmt.Sprintf("shard_%d", b)
		create_queries := []string{
			fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schema),
			fmt.Sprintf("CREATE SEQUENCE IF NOT EXISTS %s.categories_id_seq START WITH 1000", schema),
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.users (
				user_id BIGINT PRIMARY KEY,
				monthly_limit DOUBLE PRECISION,
				monthly_spendings_sum DOUBLE PRECISION NOT NULL DEFAULT 0
			)`, schema),
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.categories (
				id BIGINT PRIMARY KEY DEFAULT nextval('%s.categories_id_seq'),
				user_id BIGINT NOT NULL DEFAULT 0,
				display_name TEXT NOT NULL,
				is_default BOOLEAN NOT NULL DEFAULT FALSE,
				UNIQUE (user_id, display_name)
			)`, schema, schema),
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.spendings (
				spend_id UUID PRIMARY KEY,
				user_id BIGINT NOT NULL,
				name TEXT NOT NULL,
				amount DOUBLE PRECISION NOT NULL,
				category_id BIGINT NOT NULL,
				created_at BIGINT NOT NULL
			)`, schema),
			fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_spendings_user_created ON %s.spendings (user_id, created_at DESC)", schema),
		}
		for _, query := range create_queries {
			if _, err := pool.Exec(ctx, query); err != nil {
				return errors.Wrapf(err, "создание шарда %d", b)
			}
		}
		_, err := pool.Exec(ctx, fmt.Sprintf(`
			INSERT INTO %s.categories (id, user_id, display_name, is_default) VALUES
			(1, 0, 'Продукты', true),
			(2, 0, 'Транспорт', true),
			(3, 0, 'Развлечения', true),
			(4, 0, 'Здоровье', true),
			(5, 0, 'Другое', true)
			ON CONFLICT DO NOTHING
		`, schema))
		if err != nil {
			return errors.Wrapf(err, "заполнение шарда %d", b)
		}
	}
	return nil
}

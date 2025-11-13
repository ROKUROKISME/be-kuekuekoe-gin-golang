package config

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

var (
	RedisCtx = context.Background()
)

func NewRedis(cfg *viper.Viper) *redis.Client {
	host := cfg.GetString("redis.host")
	port := cfg.GetString("redis.port")
	password := cfg.GetString("redis.password")
	db := cfg.GetInt("redis.db")

	addr := fmt.Sprintf("%s:%s", host, port)

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := client.Ping(RedisCtx).Err(); err != nil {
		logrus.Fatalf("❌ Gagal konek Redis: %v", err)
	}

	logrus.Infof("✅ Redis connected: %s", addr)
	return client
}

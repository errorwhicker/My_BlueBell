package redis

import (
	"fmt"
	"github.com/go-redis/redis"
	"web_app/setting"
)

// 声明全局变量
var client *redis.Client

// Init 初始化连接
func Init(cfg *setting.RedisConfig) (err error) {
	client = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d",
			cfg.Host,
			cfg.Port,
		),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})
	var pong string //如果能输出 PONG <nil>，那就百分百说明Redis也连上了
	pong, err = client.Ping().Result()
	fmt.Println(pong)
	return
}
func Close() {
	_ = client.Close()
}

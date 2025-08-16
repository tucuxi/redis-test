package main

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	c := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	l := NewRedisLimiter(c, 10, 10*time.Second)

	for i := 0; i < 100; i++ {
		log.Println(l.Take("user2"))
		time.Sleep(250 * time.Millisecond)
	}
}

type RedisLimiter struct {
	c *redis.Client
	n int
	d time.Duration
}

func NewRedisLimiter(c *redis.Client, n int, d time.Duration) *RedisLimiter {
	return &RedisLimiter{c: c, n: n, d: d}
}

func (l *RedisLimiter) Take(user string) bool {
	ctx := context.Background()
	if err := l.c.SetNX(ctx, user, l.n, l.d).Err(); err != nil {
		panic(err)
	}
	n, err := l.c.DecrBy(ctx, user, 1).Result()
	if err != nil {
		panic(err)
	}
	return n >= 0
}

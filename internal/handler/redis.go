package handler

import (
	"encoding/json"
	"log"

	"github.com/gomodule/redigo/redis"
)

const messageChannel = "slack:messages"

type RedisPubSub struct {
	pool *redis.Pool
}

func NewRedisPubSub(addr string) *RedisPubSub {
	return &RedisPubSub{
		pool: &redis.Pool{
			MaxIdle: 10,
			Dial: func() (redis.Conn, error) {
				return redis.Dial("tcp", addr)
			},
		},
	}
}

// Publish sends a room message to all server instances via Redis.
func (r *RedisPubSub) Publish(msg map[string]interface{}) error {
	conn := r.pool.Get()
	defer conn.Close()

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = conn.Do("PUBLISH", messageChannel, data)
	return err
}

// Subscribe listens on the shared channel and calls onMessage for each delivery.
// Runs in a background goroutine — call once at startup.
func (r *RedisPubSub) Subscribe(onMessage func(roomID string, msg map[string]interface{})) {
	conn := r.pool.Get()
	psc := redis.PubSubConn{Conn: conn}

	if err := psc.Subscribe(messageChannel); err != nil {
		log.Println("redis subscribe error:", err)
		conn.Close()
		return
	}

	go func() {
		defer conn.Close()
		for {
			switch v := psc.Receive().(type) {
			case redis.Message:
				var msg map[string]interface{}
				if err := json.Unmarshal(v.Data, &msg); err != nil {
					log.Println("redis message parse error:", err)
					continue
				}
				roomID, _ := msg["roomID"].(string)
				if roomID != "" {
					onMessage(roomID, msg)
				}
			case error:
				log.Println("redis pubsub error:", v)
				return
			}
		}
	}()
}

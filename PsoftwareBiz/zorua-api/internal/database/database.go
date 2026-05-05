package database

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
)

type Database struct {
	rdb *redis.Client
	ctx context.Context
}

type User struct {
	Password         string `json:"password,omitempty"`
	Concurrency      int    `json:"concurrency,string,omitempty"`
	ConcurrencyInUse int    `json:"concurrency_in_use,string,omitempty"`
	BandwidthTotal   int64  `json:"bandwidth_total,string,omitempty"`
	BandwidthUsed    int64  `json:"bandwidth_used,string,omitempty"`
	ExpiresAt        int64  `json:"expires_at,string,omitempty"`
	Network          string `json:"network,omitempty"`
}

func New(uri, password string, db int) *Database {
	rdb := redis.NewClient(&redis.Options{
		Addr:     uri,
		Password: password,
		DB:       db,
	})

	d := &Database{
		rdb: rdb,
		ctx: context.Background(),
	}

	return d
}

func (db *Database) Get(key string) (*User, error) {
	fields, err := db.rdb.HGetAll(db.ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	} else if len(fields) == 0 {
		return nil, fmt.Errorf("user not found")
	}

	jsonData, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal user data: %w", err)
	}

	var user User
	if err := json.Unmarshal(jsonData, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user data: %w", err)
	}

	return &user, nil
}

func (db *Database) Set(key string, user interface{}) error {
	jsonData, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user data: %w", err)
	}

	var fields map[string]interface{}
	if err := json.Unmarshal(jsonData, &fields); err != nil {
		return fmt.Errorf("failed to unmarshal user data: %w", err)
	}

	if err := db.rdb.HMSet(db.ctx, key, fields).Err(); err != nil {
		return fmt.Errorf("failed to set user: %w", err)
	}

	return nil
}

func (db *Database) Delete(key string) error {
	result, err := db.rdb.Del(db.ctx, key).Result()
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if result == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (db *Database) GetAllKeys() ([]string, error) {
	keys, err := db.rdb.Keys(db.ctx, "*").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get all keys: %w", err)
	}

	return keys, nil
}

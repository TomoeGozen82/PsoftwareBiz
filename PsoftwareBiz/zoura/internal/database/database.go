// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package database

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"sync"
	"time"
)

type Database struct {
	rdb   *redis.Client
	ctx   context.Context
	cache *Cache
}

type Cache struct {
	items map[string]*CacheItem
	mu    sync.RWMutex
}

type CacheItem struct {
	user      *User
	expiresAt time.Time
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

func NewCache() *Cache {
	return &Cache{
		items: make(map[string]*CacheItem),
	}
}

func (c *Cache) Set(key string, user *User, duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = &CacheItem{
		user:      user,
		expiresAt: time.Now().Add(duration),
	}
}

func (c *Cache) Get(key string) (*User, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return nil, false
	}

	if time.Now().After(item.expiresAt) {
		c.mu.RUnlock()
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		c.mu.RLock()
		return nil, false
	}

	return item.user, true
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

func New(uri, password string, db int) *Database {
	rdb := redis.NewClient(&redis.Options{
		Addr:     uri,
		Password: password,
		DB:       db,
	})

	d := &Database{
		rdb:   rdb,
		ctx:   context.Background(),
		cache: NewCache(),
	}

	return d
}

func (db *Database) Get(key string) (*User, error) {
	if cachedUser, found := db.cache.Get(key); found {
		return cachedUser, nil
	}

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

	db.cache.Set(key, &user, 5*time.Minute)

	return &user, nil
}

func (db *Database) Set(key string, user *User) error {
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

	db.cache.Set(key, user, 5*time.Minute)

	return nil
}

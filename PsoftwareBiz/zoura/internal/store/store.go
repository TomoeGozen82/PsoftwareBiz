package store

import (
	"github.com/dropout1337/gopool"
	"sync"
	"time"
	"zorua/internal/configuration"
	"zorua/internal/database"
	"zorua/pkg/logging"
)

var (
	threads   = make(map[string]*gopool.ConcurrencyPool)
	bandwidth = make(map[string]int64)

	mu sync.RWMutex
)

func init() {
	db := database.New(configuration.Cfg.Redis.Host, configuration.Cfg.Redis.Password, configuration.Cfg.Proxy.Database)

	go func() {
		for {
			time.Sleep(5 * time.Second)

			// Handle bandwidth updates
			mu.Lock()
			localBandwidth := make(map[string]int64)
			for name, bw := range bandwidth {
				localBandwidth[name] = bw
				bandwidth[name] = 0
			}
			mu.Unlock()

			// Update bandwidth in database
			for name, bw := range localBandwidth {
				result, err := db.Get(name)
				if err != nil {
					logging.Logger.Errorf("Failed to get user %s: %v", name, err)
					continue
				}

				err = db.Set(name, &database.User{
					BandwidthUsed: result.BandwidthUsed + bw,
				})
				if err != nil {
					logging.Logger.Errorf("Failed to set bandwidth for user %s: %v", name, err)
					continue
				}
			}

			// Handle thread count updates
			mu.RLock()
			threadUpdates := make(map[string]int)
			for name, thread := range threads {
				threadUpdates[name] = thread.GetCurrentThreadCount()
			}
			mu.RUnlock()

			// Update thread counts in database
			for name, count := range threadUpdates {
				err := db.Set(name, &database.User{
					ConcurrencyInUse: count,
				})
				if err != nil {
					//logging.Logger.Errorf("Failed to update thread count for user %s: %v", name, err)
				}
			}
		}
	}()
}

func GetConcurrencyPool(name string, currThreads int) *gopool.ConcurrencyPool {
	mu.Lock()
	defer mu.Unlock()

	pool, ok := threads[name]
	if !ok {
		pool = gopool.New(currThreads)
		threads[name] = pool
	}

	if currThreads != pool.GetMaxThreads() {
		pool.SetMaxThreads(currThreads)
	}

	return pool
}

func IncreaseBandwidth(name string, amount int64) {
	mu.Lock()
	defer mu.Unlock()

	bandwidth[name] += amount
}

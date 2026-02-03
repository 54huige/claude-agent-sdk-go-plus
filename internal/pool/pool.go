// Package pool provides goroutine pool management using ants.
package pool

import (
	"sync"

	"github.com/panjf2000/ants/v2"
)

const (
	// DefaultPoolSize is the default goroutine pool size.
	DefaultPoolSize = 10000
)

var (
	defaultPool *ants.Pool
	once        sync.Once
	poolMu      sync.RWMutex
)

// Init initializes the default goroutine pool with the given size.
// If size is 0, DefaultPoolSize is used.
func Init(size int) error {
	var err error
	once.Do(func() {
		if size <= 0 {
			size = DefaultPoolSize
		}
		defaultPool, err = ants.NewPool(size, ants.WithPreAlloc(false))
	})
	return err
}

// Submit submits a task to the default pool.
// If the pool is not initialized, it will be initialized with default size.
func Submit(task func()) error {
	poolMu.RLock()
	if defaultPool == nil {
		poolMu.RUnlock()
		if err := Init(DefaultPoolSize); err != nil {
			return err
		}
		poolMu.RLock()
	}
	defer poolMu.RUnlock()
	return defaultPool.Submit(task)
}

// Release releases the default pool.
func Release() {
	poolMu.Lock()
	defer poolMu.Unlock()
	if defaultPool != nil {
		defaultPool.Release()
		defaultPool = nil
		once = sync.Once{} // Reset once for potential re-initialization
	}
}

// Running returns the number of running goroutines in the default pool.
func Running() int {
	poolMu.RLock()
	defer poolMu.RUnlock()
	if defaultPool == nil {
		return 0
	}
	return defaultPool.Running()
}

// Free returns the number of available goroutines in the default pool.
func Free() int {
	poolMu.RLock()
	defer poolMu.RUnlock()
	if defaultPool == nil {
		return 0
	}
	return defaultPool.Free()
}

// Cap returns the capacity of the default pool.
func Cap() int {
	poolMu.RLock()
	defer poolMu.RUnlock()
	if defaultPool == nil {
		return 0
	}
	return defaultPool.Cap()
}

// Tune changes the capacity of the default pool.
func Tune(size int) {
	poolMu.RLock()
	defer poolMu.RUnlock()
	if defaultPool != nil {
		defaultPool.Tune(size)
	}
}

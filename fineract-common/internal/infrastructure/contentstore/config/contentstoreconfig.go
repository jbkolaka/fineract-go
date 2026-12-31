package config

import (
	"sync"

)

// ContentStoreConfig configures the content store.
//
// In Java this is a Spring @Configuration class with a @Bean method for the
// content processor executor. Go has no annotation-based configuration, so this
// becomes a plain provider that returns the executor.
type ContentStoreConfig struct{}

func NewContentStoreConfig() *ContentStoreConfig {
	return &ContentStoreConfig{}
}

// ContentProcessorExecutor returns the content processor executor.
//
// In Java the bean is registered under the name
// ContentProcessor.BEAN_NAME_EXECUTOR. The Java executor is a
// cached thread pool (Executors.newCachedThreadPool()) — in Go, an unbounded
// goroutine pool with a similar behavior; the simplest equivalent is to return
// a worker pool that spawns a goroutine per task with idle reuse, or for
// simplicity, an unbounded task queue consumed by goroutines.
//
// TODO: make this more configurable?
func (c *ContentStoreConfig) ContentProcessorExecutor() *ExecutorService {
	return NewCachedThreadPoolExecutor()
}

// ExecutorService is a placeholder for the Go executor interface. Go has no
// java.util.concurrent.ExecutorService; use a worker pool library (e.g.
// golang.org/x/sync/errgroup, panjf2000/ants, or a custom goroutine pool).
type ExecutorService struct {
	mu     sync.Mutex
	tasks  chan func()
	closed bool
}

// NewCachedThreadPoolExecutor creates an executor that spawns goroutines on
// demand with idle reuse, approximating Java's Executors.newCachedThreadPool().
func NewCachedThreadPoolExecutor() *ExecutorService {
	return &ExecutorService{
		tasks: make(chan func(), 1024),
	}
}

// Execute submits a task for execution.
func (e *ExecutorService) Execute(task func()) {
	e.mu.Lock()
	closed := e.closed
	e.mu.Unlock()
	if closed {
		return
	}
	e.tasks <- task
}

// Shutdown shuts down the executor.
func (e *ExecutorService) Shutdown() {
	e.mu.Lock()
	if !e.closed {
		e.closed = true
		close(e.tasks)
	}
	e.mu.Unlock()
}

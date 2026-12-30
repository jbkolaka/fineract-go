package async

import (
	taskexecutorconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// SpringAsyncConfig configures the async task executors.
//
// In Java this is a Spring @Configuration class implementing AsyncConfigurer
// with @EnableAsync and @Bean methods for ThreadPoolTaskExecutor instances. Go
// has no annotation-based async configuration, so this becomes a plain provider
// that returns the executors. Register the executors in your DI/worker setup
// (e.g. a pool of goroutines or a worker pool library) using the bean names
// from TaskExecutorConstant.
type SpringAsyncConfig struct{}

func NewSpringAsyncConfig() *SpringAsyncConfig {
	return &SpringAsyncConfig{}
}

// LoanCOBCatchUpThreadPoolTaskExecutor returns the task executor for the loan
// COB catch-up task. In Java the bean is registered under
// TaskExecutorConstant.LOAN_COB_CATCH_UP_TASK_EXECUTOR_BEAN_NAME.
//
// The Java executor is a ThreadPoolTaskExecutor with maxPoolSize = 1 — a single
// worker. In Go, use a worker pool of size 1 (e.g. a buffered channel of size 1
// with a single consumer goroutine, or a semaphore/errgroup) — adjust to your
// worker pool library.
func (c *SpringAsyncConfig) LoanCOBCatchUpThreadPoolTaskExecutor() *taskexecutorconfig.TaskExecutor {
	executor := taskexecutorconfig.NewTaskExecutor()
	executor.SetMaxPoolSize(1)
	return executor
}

// WorkingCapitalLoanCOBCatchUpThreadPoolTaskExecutor returns the task executor
// for the working capital loan COB catch-up task. In Java the bean is
// registered under
// TaskExecutorConstant.WORKING_CAPITAL_LOAN_COB_CATCH_UP_TASK_EXECUTOR_BEAN_NAME.
func (c *SpringAsyncConfig) WorkingCapitalLoanCOBCatchUpThreadPoolTaskExecutor() *taskexecutorconfig.TaskExecutor {
	executor := taskexecutorconfig.NewTaskExecutor()
	executor.SetMaxPoolSize(1)
	return executor
}

// AsyncUncaughtExceptionHandler returns the handler for uncaught exceptions
// from async tasks.
func (c *SpringAsyncConfig) AsyncUncaughtExceptionHandler() *CustomAsyncExceptionHandler {
	return NewCustomAsyncExceptionHandler()
}

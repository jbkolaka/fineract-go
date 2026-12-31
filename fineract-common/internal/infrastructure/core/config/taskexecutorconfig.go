package config

// TaskExecutorConfig configures the task executors.
type TaskExecutorConfig struct {
	fineractProperties *FineractProperties
}

func NewTaskExecutorConfig(fineractProperties *FineractProperties) *TaskExecutorConfig {
	return &TaskExecutorConfig{fineractProperties: fineractProperties}
}

// FineractDefaultThreadPoolTaskExecutor returns the default task executor.
func (c *TaskExecutorConfig) FineractDefaultThreadPoolTaskExecutor() *ThreadPoolTaskExecutor {
	executor := NewThreadPoolTaskExecutor()
	executor.SetCorePoolSize(c.fineractProperties.TaskExecutor.DefaultTaskExecutorCorePoolSize)
	executor.SetMaxPoolSize(c.fineractProperties.TaskExecutor.DefaultTaskExecutorMaxPoolSize)
	return executor
}

// FineractConfigurableThreadPoolTaskExecutor returns the configurable task
// executor (prototype scope in Java — a new instance per call in Go).
func (c *TaskExecutorConfig) FineractConfigurableThreadPoolTaskExecutor() *ThreadPoolTaskExecutor {
	executor := NewThreadPoolTaskExecutor()
	executor.SetCorePoolSize(c.fineractProperties.TaskExecutor.DefaultTaskExecutorCorePoolSize)
	executor.SetMaxPoolSize(c.fineractProperties.TaskExecutor.DefaultTaskExecutorMaxPoolSize)
	return executor
}

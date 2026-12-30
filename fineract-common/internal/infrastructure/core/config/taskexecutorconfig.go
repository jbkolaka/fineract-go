// Source: fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/config/TaskExecutorConfig.java
package config

// TaskExecutor is a lightweight Go counterpart of Spring's
// ThreadPoolTaskExecutor: it describes the pool settings used by the async
// configuration. Execution itself is left to the application's worker pool.
type TaskExecutor struct {
	corePoolSize     int
	maxPoolSize      int
	queueCapacity    int
	threadNamePrefix string
}

// NewTaskExecutor creates a TaskExecutor with Spring's default pool settings.
func NewTaskExecutor() *TaskExecutor {
	return &TaskExecutor{
		corePoolSize:  1,
		maxPoolSize:   1,
		queueCapacity: 1,
	}
}

func (e *TaskExecutor) CorePoolSize() int {
	if e == nil {
		return 0
	}
	return e.corePoolSize
}

func (e *TaskExecutor) SetCorePoolSize(size int) *TaskExecutor {
	if e != nil {
		e.corePoolSize = size
	}
	return e
}

func (e *TaskExecutor) MaxPoolSize() int {
	if e == nil {
		return 0
	}
	return e.maxPoolSize
}

func (e *TaskExecutor) SetMaxPoolSize(size int) *TaskExecutor {
	if e != nil {
		e.maxPoolSize = size
	}
	return e
}

func (e *TaskExecutor) QueueCapacity() int {
	if e == nil {
		return 0
	}
	return e.queueCapacity
}

func (e *TaskExecutor) SetQueueCapacity(capacity int) *TaskExecutor {
	if e != nil {
		e.queueCapacity = capacity
	}
	return e
}

func (e *TaskExecutor) ThreadNamePrefix() string {
	if e == nil {
		return ""
	}
	return e.threadNamePrefix
}

func (e *TaskExecutor) SetThreadNamePrefix(prefix string) *TaskExecutor {
	if e != nil {
		e.threadNamePrefix = prefix
	}
	return e
}

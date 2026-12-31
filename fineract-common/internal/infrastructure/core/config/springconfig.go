package config

import (
	"runtime"
)

const (
	awaitTerminationSeconds = 60
	defaultQueueCapacity    = 100
)

// SpringConfig configures Spring-specific infrastructure (event executor,
// application event multicaster, security context holder strategy).
//
// In Java this is a @Configuration with @Bean methods. Go has no Spring event
// multicaster or security context holder — the equivalents are your own
// event bus / context mechanism.
type SpringConfig struct{}

func NewSpringConfig() *SpringConfig {
	return &SpringConfig{}
}

// FineractEventExecutor returns the event executor.
func (c *SpringConfig) FineractEventExecutor(
	builder *ThreadPoolTaskExecutorBuilder,
	configuredCore, configuredMax, configuredQueueCapacity int,
) *ThreadPoolTaskExecutor {
	cpus := runtime.NumCPU()
	smartCore := cpus * 2
	smartMax := cpus * 5

	coreSize := smartCore
	if configuredCore > 0 {
		coreSize = configuredCore
	}
	rawMaxSize := smartMax
	if configuredMax > 0 {
		rawMaxSize = configuredMax
	}
	queueCapacity := defaultQueueCapacity
	if configuredQueueCapacity >= 0 {
		queueCapacity = configuredQueueCapacity
	}

	finalMaxSize := rawMaxSize
	if coreSize > finalMaxSize {
		finalMaxSize = coreSize
	}

	executor := builder.ThreadNamePrefix("FineractEvent-").CorePoolSize(coreSize).MaxPoolSize(finalMaxSize).
		QueueCapacity(queueCapacity).Build()

	executor.SetRejectedExecutionHandler(NewThreadPoolExecutorCallerRunsPolicy())
	executor.SetTaskDecorator(isolateFromCallerThread)
	executor.SetWaitForTasksToCompleteOnShutdown(true)
	executor.SetAwaitTerminationSeconds(awaitTerminationSeconds)

	return executor
}

// isolateFromCallerThread preserves the thread-local context and isolates the
// caller's request attributes.
func isolateFromCallerThread(task func()) func() {
	preservingContext := ThreadLocalContextUtilPreservingContext(task)
	return func() {
		callerRequest := RequestContextHolderGetRequestAttributes()
		RequestContextHolderResetRequestAttributes()
		defer func() {
			RequestContextHolderSetRequestAttributes(callerRequest)
		}()
		preservingContext()
	}
}

// ApplicationEventMulticaster returns the application event multicaster.
func (c *SpringConfig) ApplicationEventMulticaster(taskExecutor *ThreadPoolTaskExecutor) *SimpleApplicationEventMulticaster {
	multicaster := NewSimpleApplicationEventMulticaster()
	multicaster.SetTaskExecutor(NewDelegatingSecurityContextAsyncTaskExecutor(taskExecutor))
	return multicaster
}

// OverrideSecurityContextHolderStrategy overrides the security context holder
// strategy to MODE_INHERITABLETHREADLOCAL. In Java this is a
// MethodInvokingFactoryBean; in Go it's the equivalent initialization call.
func (c *SpringConfig) OverrideSecurityContextHolderStrategy() {
	SecurityContextHolderSetStrategyName(SecurityContextHolderModeInheritableThreadLocal)
}

// SecurityContextHolderStrategy returns the security context holder strategy.
func (c *SpringConfig) SecurityContextHolderStrategy() SecurityContextHolderStrategy {
	return SecurityContextHolderGetContextHolderStrategy()
}

package persistence

import (
	"context"
	"log"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// AfterTransactionWork runs work once the current transaction has completed and
// has given back its connection.
//
// A TransactionSynchronization.afterCompletion callback is too early for work
// that opens a transaction of its own: it runs while the completed transaction's
// connection is still bound and checked out, so the new transaction needs a
// second connection from the pool — and with every worker of a saturated pool
// holding one, it waits for the pool's timeout. Work registered here is instead
// run by ExtendedJpaTransactionManager and ExtendedDataSourceTransactionManager
// at the very end of their cleanup, after the connection has been released and
// the transaction's row locks are gone, in the order it was registered.
//
// Without an active transaction synchronization the work runs at once. A failure
// of one piece of work is logged and does not prevent the others from running,
// nor reaches the transaction manager.
//
// Work that completes under a transaction no Fineract transaction manager
// cleans up — one run by another manager, or a scope that has synchronization
// but no actual transaction — waits on its thread until the next Fineract
// transaction there cleans up, or until a caller drains it with RunReadyWork()
// at a point of its own, as the COB writers do at the end of their step. Pooled
// threads serve every tenant, so the work keeps the tenant and data source
// context it was registered under and runs in it, whichever tenant the thread
// serves when it runs.
//
// Go has no ThreadLocal — the Java ThreadLocal<Deque<Runnable>> READY and
// ThreadLocal<Boolean> RUNNING are replaced by goroutine-scoped state: the
// idiomatic Go approach is to carry the ready queue in a context.Context (the
// RunAfterCompletion takes the ctx and registers against the transaction
// context), or use a per-request state struct. My conversion below uses
// package-level state guarded by a mutex as a placeholder — flagged as NOT
// goroutine-safe-per-request the way the Java ThreadLocal is. The correct Go
// design: carry the ready queue in the request's context.
type AfterTransactionWork struct{}

// RunAfterCompletion runs work after the current transaction has completed,
// whatever its outcome, or at once when there is no transaction synchronization.
func RunAfterCompletion(ctx context.Context, work func()) {
	if !transactionSynchronizationManagerIsSynchronizationActive() {
		runSafely(work)
		return
	}
	tenant := service.GetTenant()
	dataSourceContext := service.GetDataSourceContext()
	inRegisteringContext := inContext(ctx, tenant, dataSourceContext, work)
	// Held by the transaction's own synchronization until that transaction
	// completes: work registered by an outer transaction must not run when an
	// inner one, started inside it, completes first.
	transactionSynchronizationManagerRegisterSynchronization(func(status int) {
		readyQueueFromContext(ctx).PushBack(inRegisteringContext)
	})
}

// RunReadyWork runs the work of the transactions that have completed on this
// thread. Called by the Fineract transaction managers once a transaction's
// resources have been cleaned up, and by callers that must not leave work
// behind on the thread, at a point where no transaction is open, such as the
// end of a batch step.
func RunReadyWork(ctx context.Context) {
	ready := readyQueueFromContext(ctx)
	if ready.IsEmpty() {
		return
	}
	for work := ready.PollFirst(); work != nil; work = ready.PollFirst() {
		runSafely(work.(func()))
	}
}

func inContext(ctx context.Context, tenant *service.Tenant, dataSourceContext string, work func()) func() {
	return func() {
		previousTenant := service.GetTenant()
		previousDataSourceContext := service.GetDataSourceContext()
		service.SetTenant(tenant)
		service.SetDataSourceContext(dataSourceContext)
		defer func() {
			service.SetTenant(previousTenant)
			service.SetDataSourceContext(previousDataSourceContext)
		}()
		work()
	}
}

func runSafely(work func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("error: Work scheduled to run after a transaction failed: %v", r)
		}
	}()
	work()
}

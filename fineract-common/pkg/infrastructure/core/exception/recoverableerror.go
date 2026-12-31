package coreexception

// RecoverableError marks an exception whose failed command may be re-executed
// when retried with the same idempotency key, instead of replaying the stored
// failure.
type RecoverableError interface{}

package jpa

// JpaTransactionConfig configures the JPA transaction manager.
type JpaTransactionConfig struct{}

func NewJpaTransactionConfig() *JpaTransactionConfig {
	return &JpaTransactionConfig{}
}

// JpaTransactionManager returns the JPA transaction manager.
func (c *JpaTransactionConfig) JpaTransactionManager(
	fineractProperties *FineractProperties,
	transactionManagerCustomizers TransactionManagerCustomizersProvider,
	callbacks []TransactionLifecycleCallback,
) PlatformTransactionManager {
	readOnly := fineractProperties.Mode.IsReadOnlyMode()
	transactionManager := NewExtendedJpaTransactionManager(readOnly)
	transactionManager.SetLifecycleCallbacks(callbacks)
	transactionManager.SetValidateExistingTransaction(true)
	if customizers := transactionManagerCustomizers.GetIfAvailable(); customizers != nil {
		customizers.Customize(transactionManager)
	}
	return transactionManager
}

// JpaTransactionTemplate returns the primary transaction template.
func (c *JpaTransactionConfig) JpaTransactionTemplate(transactionManager PlatformTransactionManager) *TransactionTemplate {
	return NewTransactionTemplate(transactionManager)
}

// RequiresNewTransactionTemplate returns the REQUIRES_NEW transaction template.
func (c *JpaTransactionConfig) RequiresNewTransactionTemplate(transactionManager PlatformTransactionManager) *TransactionTemplate {
	transactionTemplate := NewTransactionTemplate(transactionManager)
	transactionTemplate.SetPropagationBehavior(PropagationRequiresNew)
	return transactionTemplate
}

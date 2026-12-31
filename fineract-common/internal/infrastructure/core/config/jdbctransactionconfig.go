package config

// JdbcTransactionConfig configures the JDBC transaction manager.
type JdbcTransactionConfig struct{}

func NewJdbcTransactionConfig() *JdbcTransactionConfig {
	return &JdbcTransactionConfig{}
}

func (c *JdbcTransactionConfig) JdbcTransactionManager(
	fineractProperties *FineractProperties,
	dataSource *RoutingDataSource,
	transactionManagerCustomizers TransactionManagerCustomizersProvider,
	callbacks []TransactionLifecycleCallback,
) PlatformTransactionManager {
	readOnly := fineractProperties.Mode.IsReadOnlyMode()
	transactionManager := NewExtendedDataSourceTransactionManager(readOnly)
	transactionManager.SetDataSource(dataSource)
	transactionManager.SetLifecycleCallbacks(callbacks)
	transactionManager.SetValidateExistingTransaction(true)
	if customizers := transactionManagerCustomizers.GetIfAvailable(); customizers != nil {
		customizers.Customize(transactionManager)
	}
	return transactionManager
}

func (c *JdbcTransactionConfig) RequiresNewTransactionJdbcTemplate(
	jdbcTransactionManager PlatformTransactionManager,
) *TransactionTemplate {
	transactionTemplate := NewTransactionTemplate(jdbcTransactionManager)
	transactionTemplate.SetPropagationBehavior(PropagationRequiresNew)
	return transactionTemplate
}

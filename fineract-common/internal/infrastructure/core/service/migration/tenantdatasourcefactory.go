package migration

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

type PoolConfig struct {
	DriverName           string
	DataSourceProperties map[string]string
	MinimumIdle          int
	MaximumPoolSize      int
	IdleTimeout          time.Duration
	ConnectionTestQuery  string
	TransactionIsolation string
}

type FineractPlatformTenantConnection struct {
	MasterPasswordHash         string
	SchemaUsername             string
	SchemaPassword             string
	SchemaServer               string
	SchemaServerPort           int
	SchemaName                 string
	SchemaConnectionParameters string
}

type TenantConnectionResolver interface {
	ResolveProtocol(driverClassName string) (string, error)
	ToDSN(protocol, host string, port int, dbName, params, username, password string) string
}

type TenantPasswordDecryptor interface {
	IsMasterPasswordHashValid(masterPasswordHash string) bool
	Decrypt(encryptedPassword string) (string, error)
}

type TenantDataSourceFactoryImpl struct {
	hikariConfig              PoolConfig
	tenantDataSource          *sql.DB
	basePoolConfig            PoolConfig
	databasePasswordEncryptor TenantPasswordDecryptor
	connectionResolver        TenantConnectionResolver
}

func NewTenantDataSourceFactory(
	hikariConfig PoolConfig,
	tenantDataSource *sql.DB,
	basePoolConfig PoolConfig,
	databasePasswordEncryptor TenantPasswordDecryptor,
	connectionResolver TenantConnectionResolver,
) *TenantDataSourceFactoryImpl {
	return &TenantDataSourceFactoryImpl{
		hikariConfig:              hikariConfig,
		tenantDataSource:          tenantDataSource,
		basePoolConfig:            basePoolConfig,
		databasePasswordEncryptor: databasePasswordEncryptor,
		connectionResolver:        connectionResolver,
	}
}

func (f *TenantDataSourceFactoryImpl) Create(
	ctx context.Context,
	tenant FineractPlatformTenant,
) (*sql.DB, error) {
	tenantIdentifier := tenant.TenantIdentifier
	var tenantConnection FineractPlatformTenantConnection
	if tenant.Connection != nil {
		tenantConnection = *tenant.Connection
	}
	if !f.databasePasswordEncryptor.IsMasterPasswordHashValid(tenantConnection.MasterPasswordHash) {
		return nil, fmt.Errorf("invalid master password")
	}

	decryptedPassword, err := f.databasePasswordEncryptor.Decrypt(tenantConnection.SchemaPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt tenant schema password: %w", err)
	}

	protocol, err := f.connectionResolver.ResolveProtocol(f.hikariConfig.DriverName)
	if err != nil {
		return nil, err
	}

	tenantDSN := f.connectionResolver.ToDSN(
		protocol,
		tenantConnection.SchemaServer,
		tenantConnection.SchemaServerPort,
		tenantConnection.SchemaName,
		tenantConnection.SchemaConnectionParameters,
		tenantConnection.SchemaUsername,
		decryptedPassword,
	)

	slog.Debug("DSN URL for tenant", "tenant", tenantIdentifier, "dsn", tenantDSN)

	dataSource, err := sql.Open(f.basePoolConfig.DriverName, tenantDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open data source for tenant %s: %w", tenantIdentifier, err)
	}

	dataSource.SetMaxIdleConns(f.basePoolConfig.MinimumIdle)
	dataSource.SetMaxOpenConns(f.basePoolConfig.MaximumPoolSize)
	dataSource.SetConnMaxIdleTime(f.basePoolConfig.IdleTimeout)

	return dataSource, nil
}

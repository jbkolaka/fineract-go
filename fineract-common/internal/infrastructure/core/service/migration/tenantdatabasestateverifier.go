package migration

import (
	"context"
	"database/sql"
	"strings"
)

const (
	tenantStoreLatestFlywayVersion        = 6
	tenantStoreLatestFlywayScriptName     = "V6__add_unique_tenant_identifier.sql"
	tenantStoreLatestFlywayScriptChecksum = -43094919

	tenantLatestFlywayVersion        = 392
	tenantLatestFlywayScriptName     = "V392__interest_recovery_conf_for_rescedule.sql"
	tenantLatestFlywayScriptChecksum = 1102395052
)

type DatabaseIndependentQueryService interface {
	IsTablePresent(ctx context.Context, dataSource *sql.DB, tableName string) (bool, error)
}

type TenantDatabaseStateVerifier struct {
	liquibaseProperties  LiquibaseProperties
	dbQueryService       DatabaseIndependentQueryService
	databaseTypeResolver DatabaseTypeResolver
}

func NewTenantDatabaseStateVerifier(
	liquibaseProperties LiquibaseProperties,
	dbQueryService DatabaseIndependentQueryService,
	databaseTypeResolver DatabaseTypeResolver,
) *TenantDatabaseStateVerifier {
	return &TenantDatabaseStateVerifier{
		liquibaseProperties:  liquibaseProperties,
		dbQueryService:       dbQueryService,
		databaseTypeResolver: databaseTypeResolver,
	}
}

func (v *TenantDatabaseStateVerifier) IsFirstLiquibaseMigration(ctx context.Context, dataSource *sql.DB) (bool, error) {
	tableName := "DATABASECHANGELOG"
	if v.databaseTypeResolver.IsPostgreSQL() {
		tableName = strings.ToLower(tableName)
	}
	present, err := v.dbQueryService.IsTablePresent(ctx, dataSource, tableName)
	if err != nil {
		return false, err
	}
	return !present, nil
}

func (v *TenantDatabaseStateVerifier) IsFlywayPresent(ctx context.Context, dataSource *sql.DB) (bool, error) {
	return v.dbQueryService.IsTablePresent(ctx, dataSource, "schema_version")
}

func (v *TenantDatabaseStateVerifier) IsLiquibaseDisabled() bool {
	return !v.liquibaseProperties.Enabled
}

func (v *TenantDatabaseStateVerifier) IsTenantStoreOnLatestUpgradableVersion(ctx context.Context, dataSource *sql.DB) (bool, error) {
	return v.isOnLatestFlywayVersion(
		ctx,
		tenantStoreLatestFlywayVersion,
		tenantStoreLatestFlywayScriptName,
		tenantStoreLatestFlywayScriptChecksum,
		dataSource,
	)
}

func (v *TenantDatabaseStateVerifier) IsTenantOnLatestUpgradableVersion(ctx context.Context, dataSource *sql.DB) (bool, error) {
	return v.isOnLatestFlywayVersion(
		ctx,
		tenantLatestFlywayVersion,
		tenantLatestFlywayScriptName,
		tenantLatestFlywayScriptChecksum,
		dataSource,
	)
}

func (v *TenantDatabaseStateVerifier) isOnLatestFlywayVersion(
	ctx context.Context,
	version int,
	scriptName string,
	checksum int,
	dataSource *sql.DB,
) (bool, error) {
	var query string
	if v.databaseTypeResolver.IsPostgreSQL() {
		query = "SELECT COUNT(script) FROM schema_version WHERE version = $1 AND script = $2 AND checksum = $3 AND success = 1"
	} else {
		query = "SELECT COUNT(script) FROM schema_version WHERE version = ? AND script = ? AND checksum = ? AND success = 1"
	}

	var result int
	err := dataSource.QueryRowContext(ctx, query, version, scriptName, checksum).Scan(&result)
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

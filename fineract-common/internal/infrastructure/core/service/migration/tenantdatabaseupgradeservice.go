package migration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
)

const (
	TenantStoreDBContext   = "tenant_store_db"
	InitialSwitchContext   = "initial_switch"
	TenantDBContext        = "tenant_db"
	CustomChangelogContext = "custom_changelog"

	ProfileLiquibaseOnly = "liquibase_only"
)

type FineractPlatformTenant struct {
	TenantIdentifier string
	Name             string
	Connection       *FineractPlatformTenantConnection
}

type TenantDetailsService interface {
	FindAllTenants(ctx context.Context) ([]FineractPlatformTenant, error)
}

type TenantDataSourceFactory interface {
	Create(ctx context.Context, tenant FineractPlatformTenant) (*sql.DB, error)
}

type FineractModeProperties struct {
	WriteEnabled bool
}

type FineractTenantProperties struct {
	Host               string
	Port               int
	Username           string
	Password           string
	Parameters         string
	Timezone           string
	Description        string
	Identifier         string
	Name               string
	ReadOnlyUsername   string
	ReadOnlyPassword   string
	ReadOnlyParameters string
	ReadOnlyName       string
}

type FineractTaskExecutorProperties struct {
	TenantUpgradeTaskExecutorCorePoolSize int
	TenantUpgradeTaskExecutorMaxPoolSize  int
	TenantUpgradeTaskExecutorQueueCap     int
}

type contextKey string

const tenantContextKey contextKey = "fineract_tenant"

func init() {
	_ = os.Setenv("liquibase.analytics.enabled", "false")
}

type TenantDatabaseUpgradeService struct {
	tenantDetailsService    TenantDetailsService
	tenantDataSource        *sql.DB
	fineractProperties      FineractProperties
	databaseStateVerifier   *TenantDatabaseStateVerifier
	liquibaseFactory        *ExtendedSpringLiquibaseFactory
	tenantDataSourceFactory TenantDataSourceFactory
	environment             Environment
}

func NewTenantDatabaseUpgradeService(
	tenantDetailsService TenantDetailsService,
	tenantDataSource *sql.DB,
	fineractProperties FineractProperties,
	databaseStateVerifier *TenantDatabaseStateVerifier,
	liquibaseFactory *ExtendedSpringLiquibaseFactory,
	tenantDataSourceFactory TenantDataSourceFactory,
	environment Environment,
) *TenantDatabaseUpgradeService {
	return &TenantDatabaseUpgradeService{
		tenantDetailsService:    tenantDetailsService,
		tenantDataSource:        tenantDataSource,
		fineractProperties:      fineractProperties,
		databaseStateVerifier:   databaseStateVerifier,
		liquibaseFactory:        liquibaseFactory,
		tenantDataSourceFactory: tenantDataSourceFactory,
		environment:             environment,
	}
}

func (s *TenantDatabaseUpgradeService) AfterPropertiesSet(ctx context.Context) error {
	if s.notLiquibaseOnlyMode() {
		if s.databaseStateVerifier.IsLiquibaseDisabled() || !s.fineractProperties.Mode.WriteEnabled {
			slog.Warn("Liquibase is disabled. Not upgrading any database.")
			if !s.fineractProperties.Mode.WriteEnabled {
				slog.Warn("Liquibase is disabled because the current instance is configured as a non-write Fineract instance")
			}
			return nil
		}
	}

	if err := s.upgradeTenantStore(ctx); err != nil {
		return fmt.Errorf("error while migrating the schema: %w", err)
	}
	if err := s.upgradeIndividualTenants(ctx); err != nil {
		return fmt.Errorf("error while migrating the schema: %w", err)
	}
	return nil
}

func (s *TenantDatabaseUpgradeService) notLiquibaseOnlyMode() bool {
	activeProfiles := s.environment.GetActiveProfiles()
	return !slices.Contains(activeProfiles, ProfileLiquibaseOnly)
}

func (s *TenantDatabaseUpgradeService) upgradeTenantStore(ctx context.Context) error {
	slog.Info("Upgrading tenant store DB",
		"host", s.fineractProperties.Tenant.Host,
		"port", s.fineractProperties.Tenant.Port,
	)
	s.logTenantStoreDetails()

	isFirst, err := s.databaseStateVerifier.IsFirstLiquibaseMigration(ctx, s.tenantDataSource)
	if err != nil {
		return err
	}

	if isFirst {
		liquibase, err := s.liquibaseFactory.Create(s.tenantDataSource, TenantStoreDBContext, InitialSwitchContext)
		if err != nil {
			return err
		}
		err = s.applyInitialLiquibase(ctx, s.tenantDataSource, liquibase, "tenant store", func(ds *sql.DB) (bool, error) {
			latest, err := s.databaseStateVerifier.IsTenantStoreOnLatestUpgradableVersion(ctx, ds)
			return !latest, err
		})
		if err != nil {
			return err
		}
	}

	liquibase, err := s.liquibaseFactory.Create(s.tenantDataSource, TenantStoreDBContext)
	if err != nil {
		return err
	}
	if err := liquibase.AfterPropertiesSet(ctx); err != nil {
		return err
	}

	slog.Info("Tenant store upgrade finished")
	return nil
}

func (s *TenantDatabaseUpgradeService) logTenantStoreDetails() {
	tenant := s.fineractProperties.Tenant
	slog.Info("- fineract.tenant.username", "value", tenant.Username)
	slog.Info("- fineract.tenant.password", "value", "****")
	slog.Info("- fineract.tenant.parameters", "value", tenant.Parameters)
	slog.Info("- fineract.tenant.timezone", "value", tenant.Timezone)
	slog.Info("- fineract.tenant.description", "value", tenant.Description)
	slog.Info("- fineract.tenant.identifier", "value", tenant.Identifier)
	slog.Info("- fineract.tenant.name", "value", tenant.Name)
	slog.Info("- liquibase.analytics.enabled", "value", os.Getenv("liquibase.analytics.enabled"))

	if strings.TrimSpace(tenant.ReadOnlyUsername) != "" {
		slog.Info("- fineract.tenant.readonly.username", "value", tenant.ReadOnlyUsername)
		maskedPwd := ""
		if strings.TrimSpace(tenant.ReadOnlyPassword) != "" {
			maskedPwd = "****"
		}
		slog.Info("- fineract.tenant.readonly.password", "value", maskedPwd)
		slog.Info("- fineract.tenant.readonly.parameters", "value", tenant.ReadOnlyParameters)
		slog.Info("- fineract.tenant.readonly.name", "value", tenant.ReadOnlyName)
	}
}

func (s *TenantDatabaseUpgradeService) upgradeIndividualTenants(ctx context.Context) error {
	slog.Info("Upgrading all tenants")
	tenants, err := s.tenantDetailsService.FindAllTenants(ctx)
	if err != nil {
		return err
	}

	if len(tenants) == 0 {
		slog.Info("Tenant upgrades have successfully finished")
		return nil
	}

	maxWorkers := s.fineractProperties.TaskExecutor.TenantUpgradeTaskExecutorMaxPoolSize
	if maxWorkers <= 0 {
		maxWorkers = 1
	}

	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error

	for _, tenant := range tenants {
		wg.Add(1)
		sem <- struct{}{}
		go func(t FineractPlatformTenant) {
			defer wg.Done()
			defer func() { <-sem }()

			if err := s.upgradeIndividualTenant(ctx, t); err != nil {
				mu.Lock()
				errs = append(errs, err)
				mu.Unlock()
			}
		}(tenant)
	}

	wg.Wait()

	if len(errs) == 0 {
		slog.Info("Tenant upgrades have successfully finished")
		return nil
	}

	for _, e := range errs {
		slog.Error("Exception during tenant upgrade", "error", e)
	}
	return fmt.Errorf("tenant upgrades had exceptions: %w", errors.Join(errs...))
}

func (s *TenantDatabaseUpgradeService) upgradeIndividualTenant(ctx context.Context, tenant FineractPlatformTenant) error {
	// Go equivalent of ThreadLocalContextUtil.setTenant(tenant) using context.Context
	tenantCtx := context.WithValue(ctx, tenantContextKey, tenant)

	slog.Info("Upgrade for tenant has started", "tenant", tenant.TenantIdentifier)

	ds, err := s.tenantDataSourceFactory.Create(tenantCtx, tenant)
	if err != nil {
		return fmt.Errorf("exception while upgrading tenant %s: %w", tenant.TenantIdentifier, err)
	}
	defer ds.Close()

	isFirst, err := s.databaseStateVerifier.IsFirstLiquibaseMigration(tenantCtx, ds)
	if err != nil {
		return fmt.Errorf("exception while upgrading tenant %s: %w", tenant.TenantIdentifier, err)
	}

	if isFirst {
		liquibase, err := s.liquibaseFactory.Create(
			ds,
			TenantDBContext,
			CustomChangelogContext,
			InitialSwitchContext,
			tenant.TenantIdentifier,
		)
		if err != nil {
			return fmt.Errorf("exception while upgrading tenant %s: %w", tenant.TenantIdentifier, err)
		}

		err = s.applyInitialLiquibase(tenantCtx, ds, liquibase, tenant.TenantIdentifier, func(d *sql.DB) (bool, error) {
			latest, err := s.databaseStateVerifier.IsTenantOnLatestUpgradableVersion(tenantCtx, d)
			return !latest, err
		})
		if err != nil {
			return fmt.Errorf("exception while upgrading tenant %s: %w", tenant.TenantIdentifier, err)
		}
	}

	tenantLiquibase, err := s.liquibaseFactory.Create(
		ds,
		TenantDBContext,
		CustomChangelogContext,
		tenant.TenantIdentifier,
	)
	if err != nil {
		return fmt.Errorf("exception while upgrading tenant %s: %w", tenant.TenantIdentifier, err)
	}

	if err := tenantLiquibase.AfterPropertiesSet(tenantCtx); err != nil {
		return fmt.Errorf("exception while upgrading tenant %s: %w", tenant.TenantIdentifier, err)
	}

	slog.Info("Upgrade for tenant has finished", "tenant", tenant.TenantIdentifier)
	return nil
}

func (s *TenantDatabaseUpgradeService) applyInitialLiquibase(
	ctx context.Context,
	dataSource *sql.DB,
	liquibase *ExtendedSpringLiquibase,
	id string,
	isUpgradableFn func(*sql.DB) (bool, error),
) error {
	flywayPresent, err := s.databaseStateVerifier.IsFlywayPresent(ctx, dataSource)
	if err != nil {
		return err
	}

	if flywayPresent {
		needsUpgrade, err := isUpgradableFn(dataSource)
		if err != nil {
			return err
		}
		if needsUpgrade {
			slog.Error("Cannot proceed with upgrading database", "id", id)
			slog.Error("It seems the database doesn't have the latest schema changes applied until the 1.6 release")
			return NewSchemaUpgradeNeededError("Make sure to upgrade to Fineract 1.6 first and then to a newer version")
		}
		slog.Info("This is the first Liquibase migration. We'll sync the changelog for you and then apply everything else", "id", id)
		if err := liquibase.ChangeLogSync(ctx); err != nil {
			return err
		}
		slog.Info("Liquibase changelog sync is complete")
		return nil
	}

	return liquibase.AfterPropertiesSet(ctx)
}

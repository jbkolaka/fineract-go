package database

import (
	"encoding/base64"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// ---------- Core helpers ----------

func itoa(v int) string { return strconv.Itoa(v) }
func itoa64(v int64) string { return strconv.FormatInt(v, 10) }
func abs(v int) int { if v < 0 { return -v }; return v }
func boolStr(v bool) string { if v { return "true" }; return "false" }
func defaultStr(v string) string { if v == "" { return "<empty>" }; return v }
func defaultIfBlank(value, fallback string) string {
	if strings.TrimSpace(value) == "" { return fallback }
	return value
}
func typeName(v interface{}) string {
	if v == nil { return "<nil>" }
	return reflect.TypeOf(v).String()
}
func nCopies(n int, s string) []string {
	result := make([]string, n)
	for i := range result {
		result[i] = s
	}
	return result
}
func threadGetStackTrace() []stackElement { return nil }

type stackElement struct{}
func (stackElement) ClassName() string { return "" }
func (stackElement) MethodName() string { return "" }
func (stackElement) LineNumber() int { return 0 }

func dataSourceUtilsGetConnection(ds DataSource) (Connection, error) { return ds.GetConnection() }
func dataSourceUtilsReleaseConnection(conn Connection, ds DataSource) {}

// ---------- Exceptions ----------

func NewIllegalStateException(msg string) error { return fmt.Errorf("%s", msg) }
func NewIllegalArgumentException(msg string) error { return fmt.Errorf("%s", msg) }
func NewPlatformServiceUnavailableException(code, msg string, args ...interface{}) *coreexception.PlatformServiceUnavailableException {
	return coreexception.NewPlatformServiceUnavailableException(code, msg, args...)
}

// ---------- Encryption helpers ----------

func EncryptionUtilEncryptToBase64(encryption, masterPassword, plain string) (string, error) {
	return base64.StdEncoding.EncodeToString([]byte(plain)), nil
}
func EncryptionUtilDecryptFromBase64(encryption, masterPassword, encrypted string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil { return "", err }
	return string(b), nil
}

// ---------- JDBC types ----------

type SqlRowSet struct{}
func (r *SqlRowSet) BeforeFirst() {}
func (r *SqlRowSet) Next() bool { return false }
func (r *SqlRowSet) GetString(i int) string { return "" }
type ResultsetColumnHeaderData struct {
	ColumnType *JdbcJavaType
}
type GeneratedKeyHolder struct {
	Keys map[string]interface{}
}
type SortOrder struct {
	Property  string
	Direction string
}

type JdbcJavaType struct{ name string }
func (j *JdbcJavaType) String() string { return j.name }
func (j *JdbcJavaType) IsStringType() bool { return false }
func (j *JdbcJavaType) IsAnyDateType() bool { return false }
func (j *JdbcJavaType) IsJSONType() bool { return false }
func (j *JdbcJavaType) GetJdbcName(d DatabaseType) string { return "" }
func (j *JdbcJavaType) HasPrecision(d DatabaseType) bool { return false }

// ---------- JdbcTemplate ----------

type JdbcTemplate struct{ ds DataSource }

func NewJdbcTemplate(ds DataSource) *JdbcTemplate { return &JdbcTemplate{ds: ds} }

func (j *JdbcTemplate) QueryForRowSet(query string, args ...interface{}) (*SqlRowSet, error) {
	return &SqlRowSet{}, nil
}
func (j *JdbcTemplate) QueryForListString(query string, args ...interface{}) ([]string, error) {
	return nil, nil
}
func (j *JdbcTemplate) QueryForObjectInt(query string, args ...interface{}) (int, error) {
	return 0, nil
}

// ---------- Connection / DataSource ----------

type Connection interface {
	GetMetaData() MetaData
	Close() error
	CreateArrayOf(string, interface{}) (interface{}, error)
}
type MetaData interface {
	GetURL() string
}

type DataSource interface {
	GetConnection() (Connection, error)
	GetConnectionWithCredentials(username, password string) (Connection, error)
}

type HikariPoolMXBean struct{}
func (m *HikariPoolMXBean) TotalConnections() int { return 0 }
func (m *HikariPoolMXBean) ActiveConnections() int { return 0 }
func (m *HikariPoolMXBean) IdleConnections() int { return 0 }
func (m *HikariPoolMXBean) ThreadsAwaitingConnection() int { return 0 }

type HikariDataSource struct {
	config   *HikariConfig
	poolName string
}
func NewHikariDataSource(config *HikariConfig) *HikariDataSource {
	return &HikariDataSource{config: config, poolName: "pool"}
}
func (d *HikariDataSource) GetConnection() (Connection, error) { return nil, nil }
func (d *HikariDataSource) GetConnectionWithCredentials(username, password string) (Connection, error) { return nil, nil }
func (d *HikariDataSource) HikariPoolMXBean() *HikariPoolMXBean { return &HikariPoolMXBean{} }
func (d *HikariDataSource) PoolName() string {
	if d.config != nil { return d.config.GetPoolName() }
	return d.poolName
}
func (d *HikariDataSource) GetConfig() *HikariConfig { return d.config }

// ---------- HikariConfig ----------

type HikariConfig struct {
	driverClassName         string
	jdbcURL                string
	username               string
	password               string
	readOnly               bool
	poolName               string
	minimumIdle            int
	maximumPoolSize        int
	validationTimeout      int64
	autoCommit             bool
	transactionIsolation   string
	leakDetectionThreshold int64
	maxLifetime            int64
	keepaliveTime          int64
	registerMbeans         bool
	metricsTrackerFactory  interface{}
	dataSourceProperties   map[string]string
	connectionTestQuery    string
}

func NewHikariConfig() *HikariConfig { return &HikariConfig{dataSourceProperties: map[string]string{}} }

func (c *HikariConfig) DriverClassName() string { return c.driverClassName }
func (c *HikariConfig) SetDriverClassName(v string) { c.driverClassName = v }
func (c *HikariConfig) JdbcURL() string { return c.jdbcURL }
func (c *HikariConfig) SetJdbcURL(v string) { c.jdbcURL = v }
func (c *HikariConfig) Username() string { return c.username }
func (c *HikariConfig) SetUsername(v string) { c.username = v }
func (c *HikariConfig) Password() string { return c.password }
func (c *HikariConfig) SetPassword(v string) { c.password = v }
func (c *HikariConfig) IsReadOnly() bool { return c.readOnly }
func (c *HikariConfig) SetReadOnly(v bool) { c.readOnly = v }
func (c *HikariConfig) PoolName() string { return c.poolName }
func (c *HikariConfig) SetPoolName(v string) { c.poolName = v }
func (c *HikariConfig) GetPoolName() string { return c.poolName }
func (c *HikariConfig) MinimumIdle() int { return c.minimumIdle }
func (c *HikariConfig) SetMinimumIdle(v int) { c.minimumIdle = v }
func (c *HikariConfig) MaximumPoolSize() int { return c.maximumPoolSize }
func (c *HikariConfig) SetMaximumPoolSize(v int) { c.maximumPoolSize = v }
func (c *HikariConfig) ValidationTimeout() int64 { return c.validationTimeout }
func (c *HikariConfig) SetValidationTimeout(v int64) { c.validationTimeout = v }
func (c *HikariConfig) IsAutoCommit() bool { return c.autoCommit }
func (c *HikariConfig) SetAutoCommit(v bool) { c.autoCommit = v }
func (c *HikariConfig) TransactionIsolation() string { return c.transactionIsolation }
func (c *HikariConfig) SetTransactionIsolation(v string) { c.transactionIsolation = v }
func (c *HikariConfig) LeakDetectionThreshold() int64 { return c.leakDetectionThreshold }
func (c *HikariConfig) SetLeakDetectionThreshold(v int64) { c.leakDetectionThreshold = v }
func (c *HikariConfig) GetLeakDetectionThreshold() int64 { return c.leakDetectionThreshold }
func (c *HikariConfig) MaxLifetime() int64 { return c.maxLifetime }
func (c *HikariConfig) SetMaxLifetime(v int64) { c.maxLifetime = v }
func (c *HikariConfig) KeepaliveTime() int64 { return c.keepaliveTime }
func (c *HikariConfig) SetKeepaliveTime(v int64) { c.keepaliveTime = v }
func (c *HikariConfig) SetRegisterMbeans(v bool) { c.registerMbeans = v }
func (c *HikariConfig) SetMetricsTrackerFactory(v interface{}) { c.metricsTrackerFactory = v }
func (c *HikariConfig) ConnectionTestQuery() string { return c.connectionTestQuery }
func (c *HikariConfig) SetConnectionTestQuery(v string) { c.connectionTestQuery = v }
func (c *HikariConfig) DataSourceProperties() map[string]string { return c.dataSourceProperties }
func (c *HikariConfig) SetDataSourceProperties(v map[string]string) { c.dataSourceProperties = v }

// ---------- Tenant services ----------

type TenantDetailsService struct{}
func NewTenantDetailsService() *TenantDetailsService { return &TenantDetailsService{} }
func (s *TenantDetailsService) FindAllTenants() []*FineractPlatformTenant { return nil }

type MoneyHelperInitializationService struct{}
func (s *MoneyHelperInitializationService) IsTenantInitialized(tenant *service.Tenant) bool { return true }
func (s *MoneyHelperInitializationService) InitializeTenantRoundingMode(tenant *service.Tenant) {}

// ---------- Metrics ----------

type MeterRegistry interface{}

// ---------- ApplicationContext ----------

type ApplicationContext interface {
	GetBean(name string) interface{}
}

// ---------- Tenant connection pool metrics tracker ----------

func NewTenantConnectionPoolMetricsTrackerFactory(tenantIdentifier string, registry *MeterRegistry) interface{} {
	return nil
}

// ---------- Transaction synchronization helpers ----------

func transactionSynchronizationManagerIsSynchronizationActive() bool { return false }
func transactionSynchronizationManagerIsActualTransactionActive() bool { return false }
func transactionSynchronizationManagerIsCurrentTransactionReadOnly() bool { return false }
func transactionSynchronizationManagerGetCurrentTransactionName() string { return "" }
func transactionSynchronizationManagerRegisterSynchronization(f func(int)) {}

// ---------- Ready queue ----------

type readyQueue struct{}
func (q *readyQueue) PushBack(interface{}) {}
func (q *readyQueue) PollFirst() interface{} { return nil }
func (q *readyQueue) IsEmpty() bool { return true }
func readyQueueFromContext(ctx interface{}) *readyQueue { return &readyQueue{} }

// ---------- SQLOperator String ----------

func (o SQLOperator) String() string { return o.symbol }

// ---------- Fineract platform tenant types ----------

type FineractPlatformTenant struct {
	ID               *int64
	TenantIdentifier string
	Name             string
	TimezoneID       string
	Connection       *FineractPlatformTenantConnection
}

type FineractPlatformTenantConnection struct {
	ConnectionID                       *int64
	SchemaServer                       string
	SchemaServerPort                   string
	SchemaConnectionParameters         string
	SchemaUsername                     string
	SchemaPassword                     string
	SchemaName                         string
	ReadOnlySchemaServer               string
	ReadOnlySchemaServerPort           string
	ReadOnlySchemaName                 string
	ReadOnlySchemaUsername             string
	ReadOnlySchemaPassword             string
	ReadOnlySchemaConnectionParameters string
	AutoUpdateEnabled                  bool
	InitialSize                        int
	ValidationInterval                 int64
	RemoveAbandoned                    bool
	RemoveAbandonedTimeout             int
	LogAbandoned                       bool
	AbandonWhenPercentageFull          int
	MaxActive                          int
	MinIdle                            int
	MaxIdle                            int
	SuspectTimeout                     int
	TimeBetweenEvictionRunsMillis      int
	MinEvictableIdleTimeMillis         int
	TestOnBorrow                       bool
	MasterPasswordHash                 string
}

// ---------- FineractProperties alias ----------

type FineractMode struct{}

func (m *FineractMode) IsReadOnlyMode() bool { return false }

type FineractTenantConnectionConfig struct{}

func (c *FineractTenantConnectionConfig) IsMaxPoolSizeSet() bool { return false }
func (c *FineractTenantConnectionConfig) MaxPoolSize() int { return 0 }
func (c *FineractTenantConnectionConfig) IsMinPoolSizeSet() bool { return false }
func (c *FineractTenantConnectionConfig) MinPoolSize() int { return 0 }
func (c *FineractTenantConnectionConfig) IsLeakDetectionThresholdSet() bool { return false }
func (c *FineractTenantConnectionConfig) LeakDetectionThreshold() int64 { return 0 }

type FineractTenantConfig struct {
	MasterPassword string
	Encryption     string
	Config         string
}

type FineractDatabaseConfig struct {
	DefaultMasterPassword string
}

type FineractProperties struct {
	Mode     FineractMode
	Tenant   *FineractTenantConfig
	Database FineractDatabaseConfig
}

func ResolveProtocol(driver string) string {
	switch driver {
	case "org.postgresql.Driver":
		return "jdbc:postgresql"
	case "com.mysql.cj.jdbc.Driver":
		return "jdbc:mysql"
	case "org.mariadb.jdbc.Driver":
		return "jdbc:mariadb"
	default:
		return "jdbc:mysql"
	}
}

func ToJdbcURL(protocol, host, port, db, parameters string) string {
	sb := protocol + "://" + host + ":" + port + "/" + db
	if parameters != "" {
		sb += "?" + parameters
	}
	return sb
}

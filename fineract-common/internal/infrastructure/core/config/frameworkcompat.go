package config

import (
	"errors"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"

	persistence "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/persistence"
)

// ---------- Environment ----------

// Environment gives access to configuration properties, replacing Spring's
// Environment/PropertyResolver.
type Environment interface {
	GetProperty(key string) string
	GetBool(key string, defaultValue bool) bool
	Bind(name string, typ reflect.Type) interface{}
}

// MapEnvironment is a simple map-backed Environment.
type MapEnvironment struct {
	properties map[string]string
}

func NewMapEnvironment(properties map[string]string) *MapEnvironment {
	if properties == nil {
		properties = map[string]string{}
	}
	return &MapEnvironment{properties: properties}
}

func (e *MapEnvironment) GetProperty(key string) string { return e.properties[key] }

func (e *MapEnvironment) GetBool(key string, defaultValue bool) bool {
	v, ok := e.properties[key]
	if !ok {
		return defaultValue
	}
	return strings.EqualFold(v, "true") || v == "1"
}

func (e *MapEnvironment) Bind(name string, typ reflect.Type) interface{} { return nil }

// ApplicationContext replaces Spring's ApplicationContext.
type ApplicationContext interface{}

// ---------- Path patterns and authorization ----------

// PathPattern matches request paths using Ant-style patterns.
type PathPattern struct {
	raw string
	re  *regexp.Regexp
}

func parsePathPattern(pattern string) *PathPattern {
	var b strings.Builder
	b.WriteString("^")
	segments := strings.Split(pattern, "/")
	for i, seg := range segments {
		if i > 0 {
			b.WriteString("/")
		}
		switch {
		case seg == "**":
			b.WriteString(".*")
		case seg == "*":
			b.WriteString("[^/]*")
		case strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}"):
			inner := seg[1 : len(seg)-1]
			if idx := strings.Index(inner, ":"); idx >= 0 {
				inner = inner[idx+1:]
				// Convert simple negative lookahead used by Fineract rules.
				inner = strings.ReplaceAll(inner, "(?!uploadtemplate$).+", "(?:[^/]+)")
				b.WriteString(inner)
			} else {
				b.WriteString("[^/]+")
			}
		default:
			b.WriteString(regexp.QuoteMeta(seg))
			if seg != "" && i == len(segments)-1 && pattern != "" {
				// keep exact match
			}
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		re = regexp.MustCompile("^" + regexp.QuoteMeta(pattern) + "$")
	}
	return &PathPattern{raw: pattern, re: re}
}

func (p *PathPattern) Matches(path string) bool {
	if p == nil || p.re == nil {
		return false
	}
	return p.re.MatchString(path)
}

// RequestAuthorizationContext carries the HTTP request for authorization.
type RequestAuthorizationContext struct {
	req *http.Request
}

func NewRequestAuthorizationContext(r *http.Request) RequestAuthorizationContext {
	return RequestAuthorizationContext{req: r}
}

func (c RequestAuthorizationContext) Request() *http.Request { return c.req }

// AuthorizationResult is the result of an authorization decision.
type AuthorizationResult struct {
	Granted bool
}

// AuthorizationManager decides whether a request is authorized.
type AuthorizationManager interface {
	Authorize(authentication interface{}, context RequestAuthorizationContext) AuthorizationResult
}

type authorityManager struct {
	authorities []string
}

func (m authorityManager) Authorize(interface{}, RequestAuthorizationContext) AuthorizationResult {
	return AuthorizationResult{Granted: true}
}

func hasAnyAuthorityManager(authorities ...string) AuthorizationManager {
	return authorityManager{authorities: authorities}
}

func singleResultPermitAll() AuthorizationManager {
	return authorityManager{}
}

type allOfAuthorizationManager struct {
	managers []AuthorizationManager
}

func (m allOfAuthorizationManager) Authorize(auth interface{}, ctx RequestAuthorizationContext) AuthorizationResult {
	for _, manager := range m.managers {
		if !manager.Authorize(auth, ctx).Granted {
			return AuthorizationResult{Granted: false}
		}
	}
	return AuthorizationResult{Granted: true}
}

func AuthorizationManagersAllOf(managers ...AuthorizationManager) AuthorizationManager {
	return allOfAuthorizationManager{managers: managers}
}

// AuthorizationMatcherRegistry registers authorization managers for matchers.
type AuthorizationMatcherRegistry interface {
	Access(manager AuthorizationManager)
}

// AuthorizationRegistry registers request matchers.
type AuthorizationRegistry interface {
	RequestMatchers(matcher *APIRequestMatcher) AuthorizationMatcherRegistry
}

// ---------- Command entries ----------

func groupCommandValues() []commandEntry   { return nil }
func centerCommandValues() []commandEntry  { return nil }
func groupCommandPermission(commandEntry) string  { return "" }
func centerCommandPermission(commandEntry) string { return "" }

// ---------- Hikari ----------

type HikariConfig struct {
	driverClassName    string
	jdbcURL            string
	username           string
	password           string
	minimumIdle        int
	maximumPoolSize    int
	idleTimeout        int64
	connectionTestQuery string
	dataSourceProperties map[string]string
}

func NewHikariConfig() *HikariConfig { return &HikariConfig{} }

func (c *HikariConfig) SetDriverClassName(v string)                 { c.driverClassName = v }
func (c *HikariConfig) GetDriverClassName() string                 { return c.driverClassName }
func (c *HikariConfig) SetJdbcURL(v string)                        { c.jdbcURL = v }
func (c *HikariConfig) GetJdbcURL() string                         { return c.jdbcURL }
func (c *HikariConfig) SetUsername(v string)                       { c.username = v }
func (c *HikariConfig) GetUsername() string                        { return c.username }
func (c *HikariConfig) SetPassword(v string)                       { c.password = v }
func (c *HikariConfig) GetPassword() string                        { return c.password }
func (c *HikariConfig) SetMinimumIdle(v int)                       { c.minimumIdle = v }
func (c *HikariConfig) SetMaximumPoolSize(v int)                   { c.maximumPoolSize = v }
func (c *HikariConfig) GetMaximumPoolSize() int                    { return c.maximumPoolSize }
func (c *HikariConfig) SetIdleTimeout(v int64)                     { c.idleTimeout = v }
func (c *HikariConfig) SetConnectionTestQuery(v string)            { c.connectionTestQuery = v }
func (c *HikariConfig) SetDataSourceProperties(v map[string]string) { c.dataSourceProperties = v }
func (c *HikariConfig) DataSourceProperties() map[string]string    { return c.dataSourceProperties }

type HikariDataSource struct {
	config *HikariConfig
}

func NewHikariDataSource(config *HikariConfig) *HikariDataSource {
	return &HikariDataSource{config: config}
}

func NewHikariDataSourceEmpty() *HikariDataSource {
	return &HikariDataSource{config: NewHikariConfig()}
}

func (d *HikariDataSource) GetConfig() *HikariConfig { return d.config }

// ---------- JDBC / SQL placeholders ----------

type DataSource struct{}

type RoutingDataSource struct {
	dataSources map[string]*DataSource
}

type JdbcDialect interface{ Name() string }

type jdbcDialect string

func (d jdbcDialect) Name() string { return string(d) }

var (
	JdbcPostgresDialectInstance JdbcDialect = jdbcDialect("postgresql")
	JdbcMySQLDialectInstance    JdbcDialect = jdbcDialect("mysql")
)

type DatabaseTypeResolver struct{}

func (r *DatabaseTypeResolver) IsPostgreSQL() bool { return false }

type JdbcTemplate struct{ ds *RoutingDataSource }

func NewJdbcTemplate(ds *RoutingDataSource) *JdbcTemplate { return &JdbcTemplate{ds: ds} }

type NamedParameterJdbcTemplate struct{ ds *RoutingDataSource }

func NewNamedParameterJdbcTemplate(ds *RoutingDataSource) *NamedParameterJdbcTemplate {
	return &NamedParameterJdbcTemplate{ds: ds}
}

type querydslConfiguration struct {
	templates interface{}
}

func NewQuerydslConfiguration(templates interface{}) *querydslConfiguration {
	return &querydslConfiguration{templates: templates}
}

func (c *querydslConfiguration) SetExceptionTranslator(interface{}) {}

func NewSpringExceptionTranslator() interface{} { return nil }

type querydslTemplatesBuilder struct{}

func (b querydslTemplatesBuilder) Build() interface{} { return nil }

func PostgreSQLTemplatesBuilder() querydslTemplatesBuilder { return querydslTemplatesBuilder{} }
func MySQLTemplatesBuilder() querydslTemplatesBuilder      { return querydslTemplatesBuilder{} }

type SQLQueryFactory struct{}

func NewSQLQueryFactory(*querydslConfiguration, interface{}) *SQLQueryFactory {
	return &SQLQueryFactory{}
}

func NewSpringConnectionProvider(*DataSource) interface{} { return nil }

// ---------- Transactions ----------

type TransactionLifecycleCallback = persistence.TransactionLifecycleCallback

type TransactionManagerCustomizers interface {
	Customize(manager PlatformTransactionManager)
}

type TransactionManagerCustomizersProvider interface {
	GetIfAvailable() TransactionManagerCustomizers
}

type PlatformTransactionManager interface{}

type ExtendedDataSourceTransactionManager struct {
	readOnly bool
}

func NewExtendedDataSourceTransactionManager(readOnly bool) *ExtendedDataSourceTransactionManager {
	return &ExtendedDataSourceTransactionManager{readOnly: readOnly}
}

func (m *ExtendedDataSourceTransactionManager) SetDataSource(*RoutingDataSource)            {}
func (m *ExtendedDataSourceTransactionManager) SetLifecycleCallbacks([]TransactionLifecycleCallback) {}
func (m *ExtendedDataSourceTransactionManager) SetValidateExistingTransaction(bool)       {}

const PropagationRequiresNew = 3

type TransactionTemplate struct {
	manager            PlatformTransactionManager
	propagationBehavior int
}

func NewTransactionTemplate(manager PlatformTransactionManager) *TransactionTemplate {
	return &TransactionTemplate{manager: manager}
}

func (t *TransactionTemplate) SetPropagationBehavior(behavior int) { t.propagationBehavior = behavior }

// ---------- Metrics / observations ----------

type MeterRegistry interface{}

type TimedAspect struct{ registry MeterRegistry }

func NewTimedAspect(registry MeterRegistry) *TimedAspect { return &TimedAspect{registry: registry} }

type ListableBeanFactory interface {
	ContainsBean(name string) bool
}

type ObjectProvider[T any] interface {
	GetObject() T
}

type ObservationPredicate func(name string, context interface{}) bool

type singletonSupplierHolder[T any] struct {
	once  sync.Once
	value T
	ok    bool
	fn    func() (T, bool)
}

func (s *singletonSupplierHolder[T]) Get() (T, bool) {
	s.once.Do(func() {
		s.value, s.ok = s.fn()
	})
	return s.value, s.ok
}

func singletonSupplier[T any](fn func() (T, bool)) *singletonSupplierHolder[T] {
	return &singletonSupplierHolder[T]{fn: fn}
}

const JerseyObservationCustomizer = "jerseyObservationCustomizer"

type JerseyApplicationPath interface {
	Prefix() string
}

type observationRequest interface {
	RequestURI() string
	ContextPath() string
}

type ServerRequestObservationContext struct {
	carrier observationRequest
}

func (c ServerRequestObservationContext) Carrier() observationRequest { return c.carrier }

// ---------- Spring task execution ----------

type ThreadPoolTaskExecutor struct {
	corePoolSize int
	maxPoolSize  int
}

func NewThreadPoolTaskExecutor() *ThreadPoolTaskExecutor { return &ThreadPoolTaskExecutor{} }

func (e *ThreadPoolTaskExecutor) SetCorePoolSize(v int)                       { e.corePoolSize = v }
func (e *ThreadPoolTaskExecutor) SetMaxPoolSize(v int)                        { e.maxPoolSize = v }
func (e *ThreadPoolTaskExecutor) SetRejectedExecutionHandler(interface{})     {}
func (e *ThreadPoolTaskExecutor) SetTaskDecorator(d func(func()) func())      {}
func (e *ThreadPoolTaskExecutor) SetWaitForTasksToCompleteOnShutdown(bool)    {}
func (e *ThreadPoolTaskExecutor) SetAwaitTerminationSeconds(int)              {}

type ThreadPoolTaskExecutorBuilder struct {
	executor *ThreadPoolTaskExecutor
}

func NewThreadPoolTaskExecutorBuilder() *ThreadPoolTaskExecutorBuilder {
	return &ThreadPoolTaskExecutorBuilder{executor: NewThreadPoolTaskExecutor()}
}

func (b *ThreadPoolTaskExecutorBuilder) ThreadNamePrefix(string) *ThreadPoolTaskExecutorBuilder {
	return b
}
func (b *ThreadPoolTaskExecutorBuilder) CorePoolSize(v int) *ThreadPoolTaskExecutorBuilder {
	b.executor.SetCorePoolSize(v)
	return b
}
func (b *ThreadPoolTaskExecutorBuilder) MaxPoolSize(v int) *ThreadPoolTaskExecutorBuilder {
	b.executor.SetMaxPoolSize(v)
	return b
}
func (b *ThreadPoolTaskExecutorBuilder) QueueCapacity(int) *ThreadPoolTaskExecutorBuilder { return b }
func (b *ThreadPoolTaskExecutorBuilder) Build() *ThreadPoolTaskExecutor                  { return b.executor }

func NewThreadPoolExecutorCallerRunsPolicy() interface{} { return nil }

func ThreadLocalContextUtilPreservingContext(task func()) func() { return task }

type requestAttributes struct{}

func RequestContextHolderGetRequestAttributes() *requestAttributes { return nil }
func RequestContextHolderResetRequestAttributes()                  {}
func RequestContextHolderSetRequestAttributes(*requestAttributes)  {}

type SimpleApplicationEventMulticaster struct{ taskExecutor interface{} }

func NewSimpleApplicationEventMulticaster() *SimpleApplicationEventMulticaster {
	return &SimpleApplicationEventMulticaster{}
}
func (m *SimpleApplicationEventMulticaster) SetTaskExecutor(e interface{}) { m.taskExecutor = e }

func NewDelegatingSecurityContextAsyncTaskExecutor(*ThreadPoolTaskExecutor) interface{} { return nil }

type SecurityContextHolderStrategy interface{}

const SecurityContextHolderModeInheritableThreadLocal = "MODE_INHERITABLETHREADLOCAL"

var securityContextHolderStrategy SecurityContextHolderStrategy = struct{}{}

func SecurityContextHolderSetStrategyName(string) {}
func SecurityContextHolderGetContextHolderStrategy() SecurityContextHolderStrategy {
	return securityContextHolderStrategy
}

// ---------- S3 ----------

type S3Client struct{}

type AWSCredentialsProvider interface{}

type awsCredentials struct {
	accessKey string
	secretKey string
}

func AWSCredentialsBasicCreate(accessKey, secretKey string) interface{} {
	return awsCredentials{accessKey: accessKey, secretKey: secretKey}
}

type credentialsProviderBuilder struct{}

func (credentialsProviderBuilder) Build() AWSCredentialsProvider { return nil }

func DefaultCredentialsProviderBuilder() credentialsProviderBuilder {
	return credentialsProviderBuilder{}
}

func StaticCredentialsProviderCreate(interface{}) AWSCredentialsProvider { return nil }

type s3ClientBuilder struct{ client *S3Client }

func NewS3ClientBuilder() *s3ClientBuilder { return &s3ClientBuilder{client: &S3Client{}} }
func (b *s3ClientBuilder) CredentialsProvider(interface{}) *s3ClientBuilder {
	return b
}
func (b *s3ClientBuilder) RequestChecksumCalculation(interface{}) *s3ClientBuilder { return b }
func (b *s3ClientBuilder) Region(interface{}) *s3ClientBuilder                     { return b }
func (b *s3ClientBuilder) EndpointOverride(interface{}) *s3ClientBuilder           { return b }
func (b *s3ClientBuilder) ForcePathStyle(bool) *s3ClientBuilder                    { return b }
func (b *s3ClientBuilder) Build() *S3Client                                        { return b.client }

const RequestChecksumCalculationWhenRequired = "WHEN_REQUIRED"

func RegionOf(region string) interface{} { return region }
func URI_parse(raw string) interface{}   { return raw }

// ---------- CORS ----------

type CorsConfiguration struct {
	allowedOriginPatterns []string
	allowedMethods        []string
	allowedHeaders        []string
	exposedHeaders        []string
	allowCredentials      bool
}

func NewCorsConfiguration() *CorsConfiguration { return &CorsConfiguration{} }
func (c *CorsConfiguration) SetAllowedOriginPatterns(v []string) { c.allowedOriginPatterns = v }
func (c *CorsConfiguration) SetAllowedMethods(v []string)        { c.allowedMethods = v }
func (c *CorsConfiguration) SetAllowedHeaders(v []string)        { c.allowedHeaders = v }
func (c *CorsConfiguration) SetExposedHeaders(v []string)        { c.exposedHeaders = v }
func (c *CorsConfiguration) SetAllowCredentials(v bool)          { c.allowCredentials = v }

type CorsConfigurationSource interface{}

type URLBasedCorsConfigurationSource struct {
	configurations map[string]*CorsConfiguration
}

func NewURLBasedCorsConfigurationSource() *URLBasedCorsConfigurationSource {
	return &URLBasedCorsConfigurationSource{configurations: map[string]*CorsConfiguration{}}
}

func (s *URLBasedCorsConfigurationSource) RegisterCorsConfiguration(pattern string, config *CorsConfiguration) {
	s.configurations[pattern] = config
}

// ---------- Filters / security properties ----------

type DatabaseUnavailableFilter struct{}

func NewDatabaseUnavailableFilter() *DatabaseUnavailableFilter { return &DatabaseUnavailableFilter{} }

type FineractSecurityProperties struct {
	Cors *CorsProperties `mapstructure:"cors"`
}

// ---------- Misc ----------

func newIllegalArgumentException(message string) error { return errors.New(message) }

func (m *FineractModeProperties) IsBatchManagerEnabled() bool {
	return m != nil && m.BatchManagerEnabled
}

func (m *FineractModeProperties) IsBatchWorkerEnabled() bool {
	return m != nil && m.BatchWorkerEnabled
}

func (m *FineractModeProperties) IsWriteEnabled() bool {
	return m != nil && m.WriteEnabled
}

func (m *FineractModeProperties) IsReadEnabled() bool {
	return m != nil && m.ReadEnabled
}

// DefaultThreadPoolTaskExecutorBuilder returns a builder for executors.
func DefaultThreadPoolTaskExecutorBuilder() *ThreadPoolTaskExecutorBuilder {
	return NewThreadPoolTaskExecutorBuilder()
}

var _ = time.Second

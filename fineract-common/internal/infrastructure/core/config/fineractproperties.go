package config

import (
	"log"
	"strings"
	"time"
)

// FineractProperties holds the Fineract configuration properties (prefix
// "fineract").
//
// In Java this is a @ConfigurationProperties(prefix = "fineract") class with
// nested static property classes. Go has no @ConfigurationProperties annotation;
// the properties are loaded by your config library (e.g. viper, envconfig) using
// the "fineract" prefix and the struct field names/tags.
//
// The nested static classes are flattened to top-level structs in the same
// package (Go has no nested types).
type FineractProperties struct {
	NodeID                        string `mapstructure:"nodeId"`
	IdempotencyKeyHeaderName      string `mapstructure:"idempotencyKeyHeaderName"`
	IdempotencyKeyValidationEnabled bool `mapstructure:"idempotencyKeyValidationEnabled"`

	InsecureHTTPClient  *bool  `mapstructure:"insecureHttpClient"`
	ClientConnectTimeout int64 `mapstructure:"clientConnectTimeout"`
	ClientReadTimeout    int64 `mapstructure:"clientReadTimeout"`
	ClientWriteTimeout   int64 `mapstructure:"clientWriteTimeout"`

	Tenant                  *FineractTenantProperties                 `mapstructure:"tenant"`
	Mode                    *FineractModeProperties                   `mapstructure:"mode"`
	Liquibase               *FineractLiquibaseProperties              `mapstructure:"liquibase"`
	Correlation             *FineractCorrelationProperties            `mapstructure:"correlation"`
	IPTracking              *FineractIPTrackingProperties             `mapstructure:"ipTracking"`
	PartitionedJob          *FineractPartitionedJob                   `mapstructure:"partitionedJob"`
	RemoteJobMessageHandler *FineractRemoteJobMessageHandlerProperties `mapstructure:"remoteJobMessageHandler"`
	Events                  *FineractEventsProperties                 `mapstructure:"events"`
	TaskExecutor            *FineractTaskExecutor                     `mapstructure:"taskExecutor"`
	Content                 *FineractContentProperties                `mapstructure:"content"`
	Report                  *FineractReportProperties                 `mapstructure:"report"`
	Job                     *FineractJobProperties                    `mapstructure:"job"`
	Template                *FineractTemplateProperties               `mapstructure:"template"`
	JPA                     *FineractJPAProperties                    `mapstructure:"jpa"`
	Database                *FineractDatabaseProperties               `mapstructure:"database"`
	Query                   *FineractQueryProperties                  `mapstructure:"query"`
	Hooks                   *FineractHooksProperties                  `mapstructure:"hooks"`
	API                     *FineractAPIProperties                    `mapstructure:"api"`
	Security                *FineractSecurityProperties               `mapstructure:"security"`
	Notification            *FineractNotificationProperties           `mapstructure:"notification"`
	Loan                    *FineractLoanProperties                   `mapstructure:"loan"`
	Sampling                *FineractSamplingProperties               `mapstructure:"sampling"`
	Module                  *FineractModulesProperties                `mapstructure:"module"`
	SQLValidation           *FineractSQLValidationProperties          `mapstructure:"sqlValidation"`
	InputValidation         *FineractInputValidationProperties        `mapstructure:"inputValidation"`
	Phone                   *FineractPhoneProperties                  `mapstructure:"phone"`
	Cache                   *FineractCache                            `mapstructure:"cache"`
	Retry                   *RetryProperties                          `mapstructure:"retry"`
	Defaults                *FineractDefaultValues                    `mapstructure:"defaults"`
}

type FineractTenantProperties struct {
	Host           string `mapstructure:"host"`
	Port           *int   `mapstructure:"port"`
	Username       string `mapstructure:"username"`
	Password       string `mapstructure:"password"`
	Parameters     string `mapstructure:"parameters"`
	Timezone       string `mapstructure:"timezone"`
	Identifier     string `mapstructure:"identifier"`
	Name           string `mapstructure:"name"`
	Description    string `mapstructure:"description"`
	MasterPassword string `mapstructure:"masterPassword"`
	Encryption     string `mapstructure:"encryption"`

	ReadOnlyHost       string `mapstructure:"readOnlyHost"`
	ReadOnlyPort       *int   `mapstructure:"readOnlyPort"`
	ReadOnlyUsername   string `mapstructure:"readOnlyUsername"`
	ReadOnlyPassword   string `mapstructure:"readOnlyPassword"`
	ReadOnlyParameters string `mapstructure:"readOnlyParameters"`
	ReadOnlyName       string `mapstructure:"readOnlyName"`

	Config *FineractConfigProperties `mapstructure:"config"`
}

// FineractConfigProperties overrides configurations stored in the tenants database.
type FineractConfigProperties struct {
	MinPoolSize            int   `mapstructure:"minPoolSize"`
	MaxPoolSize            int   `mapstructure:"maxPoolSize"`
	LeakDetectionThreshold int64 `mapstructure:"leakDetectionThreshold"`
}

func (c *FineractConfigProperties) IsMinPoolSizeSet() bool {
	return c.MinPoolSize != -1
}

func (c *FineractConfigProperties) IsMaxPoolSizeSet() bool {
	return c.MaxPoolSize != -1
}

func (c *FineractConfigProperties) IsLeakDetectionThresholdSet() bool {
	return c.LeakDetectionThreshold > 0
}

type FineractModeProperties struct {
	ReadEnabled          bool `mapstructure:"readEnabled"`
	WriteEnabled         bool `mapstructure:"writeEnabled"`
	BatchWorkerEnabled   bool `mapstructure:"batchWorkerEnabled"`
	BatchManagerEnabled  bool `mapstructure:"batchManagerEnabled"`
}

func (m *FineractModeProperties) IsReadOnlyMode() bool {
	return m.ReadEnabled && !m.WriteEnabled && !m.BatchWorkerEnabled && !m.BatchManagerEnabled
}

type FineractLiquibaseProperties struct {
	// The Liquibase changesets that Liquibase records as MARK_RAN and does not
	// run. The format of each changeset is <file path>::<changeset id>::<author>.
	SkipChangesets []string `mapstructure:"skipChangesets"`
}

type FineractCorrelationProperties struct {
	Enabled    bool   `mapstructure:"enabled"`
	HeaderName string `mapstructure:"headerName"`
}

type FineractIPTrackingProperties struct {
	Enabled bool `mapstructure:"enabled"`
}

type FineractPartitionedJob struct {
	PartitionedJobProperties []*PartitionedJobProperty `mapstructure:"partitionedJobProperties"`
}

type PartitionedJobProperty struct {
	JobName        string `mapstructure:"jobName"`
	ChunkSize      *int   `mapstructure:"chunkSize"`
	PartitionSize  *int   `mapstructure:"partitionSize"`
	PollInterval   *int   `mapstructure:"pollInterval"`
	// Maximum number of skipped items tolerated per step execution (per
	// partition). Independent of chunk size on purpose - deriving it from
	// chunk-size made fault tolerance a side effect of a sizing knob. Falls
	// back to chunkSize + 1 when unset, which is the historical behaviour.
	SkipLimit *int `mapstructure:"skipLimit"`
}

type FineractRemoteJobMessageHandlerProperties struct {
	SpringEvents *FineractRemoteJobMessageHandlerSpringEventsProperties `mapstructure:"springEvents"`
	JMS          *FineractRemoteJobMessageHandlerJMSProperties          `mapstructure:"jms"`
	Kafka        *FineractRemoteJobMessageHandlerKafkaProperties        `mapstructure:"kafka"`
}

type FineractRemoteJobMessageHandlerSpringEventsProperties struct {
	Enabled bool `mapstructure:"enabled"`
}

type FineractRemoteJobMessageHandlerJMSProperties struct {
	Enabled          bool   `mapstructure:"enabled"`
	RequestQueueName string `mapstructure:"requestQueueName"`
	BrokerURL        string `mapstructure:"brokerUrl"`
	BrokerUsername   string `mapstructure:"brokerUsername"`
	BrokerPassword   string `mapstructure:"brokerPassword"`
}

func (j *FineractRemoteJobMessageHandlerJMSProperties) IsBrokerPasswordProtected() bool {
	return j.BrokerUsername != "" || j.BrokerPassword != ""
}

type FineractRemoteJobMessageHandlerKafkaProperties struct {
	Enabled         bool                     `mapstructure:"enabled"`
	BootstrapServers string                   `mapstructure:"bootstrapServers"`
	Topic           *KafkaTopicProperties    `mapstructure:"topic"`
	Consumer        *KafkaConsumerProperties `mapstructure:"consumer"`
	Producer        *KafkaProperties         `mapstructure:"producer"`
	Admin           *KafkaProperties         `mapstructure:"admin"`
}

type KafkaTopicProperties struct {
	AutoCreate bool   `mapstructure:"autoCreate"`
	Name       string `mapstructure:"name"`
	Replicas   int    `mapstructure:"replicas"`
	Partitions int    `mapstructure:"partitions"`
}

type KafkaConsumerProperties struct {
	KafkaProperties
	GroupID string `mapstructure:"groupId"`
}

type KafkaProperties struct {
	ExtraPropertiesKeyValueSeparator string `mapstructure:"extraPropertiesKeyValueSeparator"`
	ExtraPropertiesSeparator          string `mapstructure:"extraPropertiesSeparator"`
	ExtraProperties                   string `mapstructure:"extraProperties"`
}

// GetExtraPropertiesMap parses the extra properties into a map.
func (k *KafkaProperties) GetExtraPropertiesMap() map[string]string {
	result := make(map[string]string)
	if k.ExtraProperties != "" && k.validateSeparators() {
		lines := strings.Split(k.ExtraProperties, k.ExtraPropertiesSeparator)
		for _, line := range lines {
			keyAndValue := strings.Split(line, k.ExtraPropertiesKeyValueSeparator)
			if len(keyAndValue) == 2 {
				result[keyAndValue[0]] = keyAndValue[1]
			} else {
				log.Printf("warn: Invalid property: %s", line)
			}
		}
	}
	return result
}

func (k *KafkaProperties) validateSeparators() bool {
	valid := k.ExtraPropertiesSeparator != "" && len(k.ExtraPropertiesSeparator) == 1 &&
		k.ExtraPropertiesKeyValueSeparator != "" && len(k.ExtraPropertiesKeyValueSeparator) == 1 &&
		k.ExtraPropertiesSeparator != k.ExtraPropertiesKeyValueSeparator
	if !valid {
		log.Printf("warn: Invalid KafkaProperties configuration, lineSeparator '%s' and keyValueSeparator '%s'",
			k.ExtraPropertiesSeparator, k.ExtraPropertiesKeyValueSeparator)
	}
	return valid
}

type FineractEventsProperties struct {
	External *FineractExternalEventsProperties `mapstructure:"external"`
}

type FineractTaskExecutor struct {
	DefaultTaskExecutorCorePoolSize       int `mapstructure:"defaultTaskExecutorCorePoolSize"`
	DefaultTaskExecutorMaxPoolSize        int `mapstructure:"defaultTaskExecutorMaxPoolSize"`
	TenantUpgradeTaskExecutorCorePoolSize int `mapstructure:"tenantUpgradeTaskExecutorCorePoolSize"`
	TenantUpgradeTaskExecutorMaxPoolSize  int `mapstructure:"tenantUpgradeTaskExecutorMaxPoolSize"`
	TenantUpgradeTaskExecutorQueueCapacity int `mapstructure:"tenantUpgradeTaskExecutorQueueCapacity"`
}

type FineractExternalEventsProperties struct {
	Enabled                  bool                                    `mapstructure:"enabled"`
	Producer                 *FineractExternalEventsProducerProperties `mapstructure:"producer"`
	PartitionSize            int                                     `mapstructure:"partitionSize"`
	ThreadPoolCorePoolSize   int                                     `mapstructure:"threadPoolCorePoolSize"`
	ThreadPoolMaxPoolSize    int                                     `mapstructure:"threadPoolMaxPoolSize"`
	ThreadPoolQueueCapacity  int                                     `mapstructure:"threadPoolQueueCapacity"`
}

type FineractExternalEventsProducerProperties struct {
	JMS   *FineractExternalEventsProducerJMSProperties   `mapstructure:"jms"`
	Kafka *FineractExternalEventsProducerKafkaProperties `mapstructure:"kafka"`
}

type FineractExternalEventsProducerJMSProperties struct {
	Enabled                         bool   `mapstructure:"enabled"`
	EventQueueName                  string `mapstructure:"eventQueueName"`
	EventTopicName                  string `mapstructure:"eventTopicName"`
	BrokerURL                       string `mapstructure:"brokerUrl"`
	BrokerUsername                  string `mapstructure:"brokerUsername"`
	BrokerPassword                  string `mapstructure:"brokerPassword"`
	ProducerCount                   int    `mapstructure:"producerCount"`
	AsyncSendEnabled                bool   `mapstructure:"asyncSendEnabled"`
	ThreadPoolTaskExecutorCorePoolSize int `mapstructure:"threadPoolTaskExecutorCorePoolSize"`
	ThreadPoolTaskExecutorMaxPoolSize  int `mapstructure:"threadPoolTaskExecutorMaxPoolSize"`
}

func (p *FineractExternalEventsProducerJMSProperties) IsBrokerPasswordProtected() bool {
	return p.BrokerUsername != "" || p.BrokerPassword != ""
}

type FineractExternalEventsProducerKafkaProperties struct {
	Enabled          bool                  `mapstructure:"enabled"`
	BootstrapServers string                `mapstructure:"bootstrapServers"`
	Topic            *KafkaTopicProperties `mapstructure:"topic"`
	Producer         *KafkaProperties      `mapstructure:"producer"`
	Admin            *KafkaProperties      `mapstructure:"admin"`
	TimeoutInSeconds int                   `mapstructure:"timeoutInSeconds"`
}

type FineractContentProperties struct {
	RegexWhitelistEnabled bool                              `mapstructure:"regexWhitelistEnabled"`
	RegexWhitelist        []string                          `mapstructure:"regexWhitelist"`
	MimeWhitelistEnabled  bool                              `mapstructure:"mimeWhitelistEnabled"`
	MimeWhitelist         []string                          `mapstructure:"mimeWhitelist"`
	DefaultBufferSize     *int                              `mapstructure:"defaultBufferSize"`
	Filesystem            *FineractContentFilesystemProperties `mapstructure:"filesystem"`
	S3                    *FineractContentS3Properties      `mapstructure:"s3"`
}

type FineractContentFilesystemProperties struct {
	Enabled    *bool  `mapstructure:"enabled"`
	RootFolder string `mapstructure:"rootFolder"`
}

type FineractContentS3Properties struct {
	Enabled                     *bool  `mapstructure:"enabled"`
	BucketName                  string `mapstructure:"bucketName"`
	AccessKey                   string `mapstructure:"accessKey"`
	SecretKey                   string `mapstructure:"secretKey"`
	Region                      string `mapstructure:"region"`
	Endpoint                    string `mapstructure:"endpoint"`
	PathStyleAddressingEnabled  *bool  `mapstructure:"pathStyleAddressingEnabled"`
}

type FineractReportProperties struct {
	Export *FineractExportProperties `mapstructure:"export"`
}

type FineractExportProperties struct {
	S3 *FineractExportS3Properties `mapstructure:"s3"`
}

type FineractExportS3Properties struct {
	BucketName string `mapstructure:"bucketName"`
	Enabled    *bool  `mapstructure:"enabled"`
}

type FineractJobProperties struct {
	StuckRetryThreshold            int                                    `mapstructure:"stuckRetryThreshold"`
	StuckPartitionTimeout          *time.Duration                         `mapstructure:"stuckPartitionTimeout"`
	LoanCOBEnabled                 bool                                   `mapstructure:"loanCobEnabled"`
	JournalEntryAggregation        *FineractJournalEntryAggregationProperties `mapstructure:"journalEntryAggregation"`
	RetainedEarningChunkSize       int                                    `mapstructure:"retainedEarningChunkSize"`
	ExecuteMissedRuns              bool                                   `mapstructure:"executeMissedRuns"`
	ResetSchedulerOnBootupEnabled  bool                                   `mapstructure:"resetSchedulerOnBootupEnabled"`
}

type FineractJournalEntryAggregationProperties struct {
	ExcludeRecentNDays *int `mapstructure:"excludeRecentNDays"`
	Enabled            bool `mapstructure:"enabled"`
	ChunkSize          *int `mapstructure:"chunkSize"`
}

type FineractTemplateProperties struct {
	RegexWhitelistEnabled bool     `mapstructure:"regexWhitelistEnabled"`
	RegexWhitelist        []string `mapstructure:"regexWhitelist"`
}

type FineractJPAProperties struct {
	StatementLoggingEnabled    bool `mapstructure:"statementLoggingEnabled"`
	ExpressionQueryCacheMaxSize int `mapstructure:"expressionQueryCacheMaxSize"`
	UpdateCallCacheMaxSize      int `mapstructure:"updateCallCacheMaxSize"`
}

type FineractDatabaseProperties struct {
	DefaultMasterPassword string `mapstructure:"defaultMasterPassword"`
}

type FineractQueryProperties struct {
	InClauseParameterSizeLimit int `mapstructure:"inClauseParameterSizeLimit"`
}

type FineractHooksProperties struct {
	AllowPrivateAddresses bool `mapstructure:"allowPrivateAddresses"`
}

type FineractAPIProperties struct {
	BodyItemSizeLimit *FineractBodyItemSizeLimitProperties `mapstructure:"bodyItemSizeLimit"`
}

type FineractBodyItemSizeLimitProperties struct {
	InlineLoanCOB int `mapstructure:"inlineLoanCob"`
}

type FineractNotificationProperties struct {
	UserNotificationSystem *UserNotificationSystemProperties `mapstructure:"userNotificationSystem"`
}

type UserNotificationSystemProperties struct {
	Enabled bool `mapstructure:"enabled"`
}

type FineractLoanProperties struct {
	TransactionProcessor       *FineractTransactionProcessorProperties `mapstructure:"transactionProcessor"`
	StatusChangeHistoryStatuses string                                `mapstructure:"statusChangeHistoryStatuses"`
}

type FineractTransactionProcessorProperties struct {
	Creocore                                              *FineractTransactionProcessorItemProperties `mapstructure:"creocore"`
	EarlyRepayment                                        *FineractTransactionProcessorItemProperties `mapstructure:"earlyRepayment"`
	MifosStandard                                         *FineractTransactionProcessorItemProperties `mapstructure:"mifosStandard"`
	HeavensFamily                                         *FineractTransactionProcessorItemProperties `mapstructure:"heavensFamily"`
	InterestPrincipalPenaltiesFees                        *FineractTransactionProcessorItemProperties `mapstructure:"interestPrincipalPenaltiesFees"`
	PrincipalInterestPenaltiesFees                        *FineractTransactionProcessorItemProperties `mapstructure:"principalInterestPenaltiesFees"`
	RBIIndia                                              *FineractTransactionProcessorItemProperties `mapstructure:"rbiIndia"`
	DuePenaltyFeeInterestPrincipalInAdvancePrincipalPenaltyFeeInterest *FineractTransactionProcessorItemProperties `mapstructure:"duePenaltyFeeInterestPrincipalInAdvancePrincipalPenaltyFeeInterest"`
	DuePenaltyInterestPrincipalFeeInAdvancePenaltyInterestPrincipalFee *FineractTransactionProcessorItemProperties `mapstructure:"duePenaltyInterestPrincipalFeeInAdvancePenaltyInterestPrincipalFee"`
	AdvancedPaymentStrategy                               *FineractTransactionProcessorItemProperties `mapstructure:"advancedPaymentStrategy"`
	ErrorNotFoundFail                                     bool                                        `mapstructure:"errorNotFoundFail"`
}

type FineractTransactionProcessorItemProperties struct {
	Enabled bool `mapstructure:"enabled"`
}

type FineractSamplingProperties struct {
	Enabled         bool   `mapstructure:"enabled"`
	SamplingRate    int    `mapstructure:"samplingRate"`
	SampledClasses  string `mapstructure:"sampledClasses"`
	ResetPeriodSec  int    `mapstructure:"resetPeriodSec"`
}

type FineractModulesProperties struct {
	Investor        *FineractInvestorModuleProperties        `mapstructure:"investor"`
	LoanOrigination *FineractLoanOriginationModuleProperties `mapstructure:"loanOrigination"`
}

type FineractInvestorModuleProperties struct {
	AbstractFineractModuleProperties
}

type FineractLoanOriginationModuleProperties struct {
	AbstractFineractModuleProperties
}

type FineractSQLValidationProperties struct {
	Patterns []*FineractSQLValidationPatternProperties `mapstructure:"patterns"`
	Profiles []*FineractSQLValidationProfileProperties `mapstructure:"profiles"`
}

type FineractSQLValidationProfileProperties struct {
	Name        string                                         `mapstructure:"name"`
	Description string                                         `mapstructure:"description"`
	PatternRefs []*FineractSQLValidationPatternReferenceProperties `mapstructure:"patternRefs"`
	Enabled     *bool                                          `mapstructure:"enabled"`
}

type FineractSQLValidationPatternReferenceProperties struct {
	Name  string `mapstructure:"name"`
	Order *int   `mapstructure:"order"`
}

type FineractSQLValidationPatternProperties struct {
	Name    string `mapstructure:"name"`
	Pattern string `mapstructure:"pattern"`
}

type FineractInputValidationProperties struct {
	Patterns []*FineractInputValidationPatternProperties `mapstructure:"patterns"`
	Profiles []*FineractInputValidationProfileProperties `mapstructure:"profiles"`
}

type FineractInputValidationProfileProperties struct {
	Name        string                                           `mapstructure:"name"`
	Description string                                           `mapstructure:"description"`
	PatternRefs []*FineractInputValidationPatternReferenceProperties `mapstructure:"patternRefs"`
	Enabled     *bool                                            `mapstructure:"enabled"`
}

type FineractInputValidationPatternReferenceProperties struct {
	Name  string `mapstructure:"name"`
	Order *int   `mapstructure:"order"`
}

type FineractInputValidationPatternProperties struct {
	Name    string `mapstructure:"name"`
	Pattern string `mapstructure:"pattern"`
}

type FineractPhoneProperties struct {
	Regex string `mapstructure:"regex"`
}

type FineractCache struct {
	DefaultTemplate *FineractCacheDetails            `mapstructure:"defaultTemplate"`
	CustomTemplates map[string]*FineractCacheDetails `mapstructure:"customTemplates"`
}

type FineractCacheDetails struct {
	TTL            *time.Duration `mapstructure:"ttl"`
	MaximumEntries *int           `mapstructure:"maximumEntries"`
}

type RetryProperties struct {
	Instances *RetryInstancesProperties `mapstructure:"instances"`
}

type RetryInstancesProperties struct {
	ExecuteCommand *ExecuteCommandProperties `mapstructure:"executeCommand"`
	InlineCOB      *RetryInstanceProperties  `mapstructure:"inlineCob"`
}

type RetryInstanceProperties struct {
	MaxAttempts                  *int            `mapstructure:"maxAttempts"`
	EnableExponentialBackoff     *bool           `mapstructure:"enableExponentialBackoff"`
	ExponentialBackoffMultiplier *float64        `mapstructure:"exponentialBackoffMultiplier"`
	WaitDuration                 *time.Duration  `mapstructure:"waitDuration"`
}

type ExecuteCommandProperties struct {
	RetryInstanceProperties
	RetryExceptions []string `mapstructure:"retryExceptions"`
}

type CorsProperties struct {
	Enabled              bool     `mapstructure:"enabled"`
	AllowedOriginPatterns []string `mapstructure:"allowedOriginPatterns"`
	AllowedMethods        []string `mapstructure:"allowedMethods"`
	AllowedHeaders        []string `mapstructure:"allowedHeaders"`
	ExposedHeaders        []string `mapstructure:"exposedHeaders"`
	AllowCredentials      bool     `mapstructure:"allowCredentials"`
}

type FineractDefaultValues struct {
	OfficeID *int64 `mapstructure:"officeId"`
}

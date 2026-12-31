package coredomain

import "fmt"

// FineractPlatformTenantConnection holds tenant DB server connection details.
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

func (c *FineractPlatformTenantConnection) String() string {
	sb := c.SchemaName + ":" + c.SchemaServer + ":" + c.SchemaServerPort
	if c.SchemaConnectionParameters != "" {
		sb += "?" + c.SchemaConnectionParameters
	}
	return sb
}

// ToJdbcURL builds a JDBC URL from the given parts.
func ToJdbcURL(protocol, host, port, db, parameters string) string {
	sb := protocol + "://" + host + ":" + port + "/" + db
	if parameters != "" {
		sb += "?" + parameters
	}
	return sb
}

// ResolveProtocol resolves the JDBC protocol for the given driver class name.
func ResolveProtocol(driver string) string {
	switch driver {
	case "org.postgresql.Driver":
		return "jdbc:postgresql"
	case "com.mysql.cj.jdbc.Driver":
		return "jdbc:mysql"
	case "org.mariadb.jdbc.Driver":
		return "jdbc:mariadb"
	default:
		panic(fmt.Sprintf("Unsupported JDBC driver: %s", driver))
	}
}

func (c *FineractPlatformTenantConnection) Equal(other *FineractPlatformTenantConnection) bool {
	if c == nil && other == nil {
		return true
	}
	if c == nil || other == nil {
		return false
	}
	return int64PtrEqual(c.ConnectionID, other.ConnectionID) &&
		c.SchemaServer == other.SchemaServer &&
		c.SchemaServerPort == other.SchemaServerPort &&
		c.SchemaConnectionParameters == other.SchemaConnectionParameters &&
		c.SchemaUsername == other.SchemaUsername &&
		c.SchemaPassword == other.SchemaPassword &&
		c.SchemaName == other.SchemaName &&
		c.ReadOnlySchemaServer == other.ReadOnlySchemaServer &&
		c.ReadOnlySchemaServerPort == other.ReadOnlySchemaServerPort &&
		c.ReadOnlySchemaName == other.ReadOnlySchemaName &&
		c.ReadOnlySchemaUsername == other.ReadOnlySchemaUsername &&
		c.ReadOnlySchemaPassword == other.ReadOnlySchemaPassword &&
		c.ReadOnlySchemaConnectionParameters == other.ReadOnlySchemaConnectionParameters &&
		c.AutoUpdateEnabled == other.AutoUpdateEnabled &&
		c.InitialSize == other.InitialSize &&
		c.ValidationInterval == other.ValidationInterval &&
		c.RemoveAbandoned == other.RemoveAbandoned &&
		c.RemoveAbandonedTimeout == other.RemoveAbandonedTimeout &&
		c.LogAbandoned == other.LogAbandoned &&
		c.AbandonWhenPercentageFull == other.AbandonWhenPercentageFull &&
		c.MaxActive == other.MaxActive &&
		c.MinIdle == other.MinIdle &&
		c.MaxIdle == other.MaxIdle &&
		c.SuspectTimeout == other.SuspectTimeout &&
		c.TimeBetweenEvictionRunsMillis == other.TimeBetweenEvictionRunsMillis &&
		c.MinEvictableIdleTimeMillis == other.MinEvictableIdleTimeMillis &&
		c.TestOnBorrow == other.TestOnBorrow &&
		c.MasterPasswordHash == other.MasterPasswordHash
}

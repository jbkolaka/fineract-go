// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/database/JavaType.java
package database

// JavaType mirrors the Java JavaType enum.
type JavaType string

const (
	JavaTypeBoolean        JavaType = "boolean"
	JavaTypeInt            JavaType = "int"
	JavaTypeLong           JavaType = "long"
	JavaTypeString         JavaType = "string"
	JavaTypeBigDecimal     JavaType = "bigdecimal"
	JavaTypeDate           JavaType = "date"
	JavaTypeLocalDate      JavaType = "localdate"
	JavaTypeLocalDateTime  JavaType = "localdatetime"
	JavaTypeObject         JavaType = "object"
)
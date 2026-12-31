package serialization

import (
	"regexp"
	"strconv"
	"strings"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	dataqueriesapi "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/datatable/api"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	database "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service/database"
)

// DataTableNameRegexPattern matches valid datatable names.
const DataTableNameRegexPattern = `^[a-zA-Z][a-zA-Z0-9\-_\s]{0,48}[a-zA-Z0-9]$`

// DataTableColumnNameRegexPattern matches valid datatable column names.
const DataTableColumnNameRegexPattern = `^[a-zA-Z][a-zA-Z0-9\-_\s]{0,}[a-zA-Z0-9]$`

var (
	dataTableNameRegex       = regexp.MustCompile(DataTableNameRegexPattern)
	dataTableColumnNameRegex = regexp.MustCompile(DataTableColumnNameRegexPattern)
)

// The parameters supported for this command.
var (
	supportedParametersForCreate = map[string]struct{}{
		dataqueriesapi.APIParamDatatableName: {},
		dataqueriesapi.APIParamSubType:       {},
		dataqueriesapi.APIParamAppTableName:  {},
		dataqueriesapi.APIParamMultiRow:      {},
		dataqueriesapi.APIParamColumns:       {},
	}

	supportedParametersForCreateColumns = map[string]struct{}{
		dataqueriesapi.APIFieldName:      {},
		dataqueriesapi.APIFieldType:      {},
		dataqueriesapi.APIFieldLength:    {},
		dataqueriesapi.APIFieldMandatory: {},
		dataqueriesapi.APIFieldCode:      {},
		dataqueriesapi.APIFieldUnique:    {},
		dataqueriesapi.APIFieldIndexed:   {},
	}

	supportedParametersForUpdate = map[string]struct{}{
		dataqueriesapi.APIParamAppTableName:  {},
		dataqueriesapi.APIParamSubType:       {},
		dataqueriesapi.APIParamChangeColumns: {},
		dataqueriesapi.APIParamAddColumns:    {},
		dataqueriesapi.APIParamDropColumns:   {},
	}

	supportedParametersForAddColumns = map[string]struct{}{
		dataqueriesapi.APIFieldName:      {},
		dataqueriesapi.APIFieldType:      {},
		dataqueriesapi.APIFieldLength:    {},
		dataqueriesapi.APIFieldMandatory: {},
		dataqueriesapi.APIFieldAfter:     {},
		dataqueriesapi.APIFieldCode:      {},
		dataqueriesapi.APIFieldUnique:    {},
		dataqueriesapi.APIFieldIndexed:   {},
	}

	supportedParametersForChangeColumns = map[string]struct{}{
		dataqueriesapi.APIFieldName:      {},
		dataqueriesapi.APIFieldNewName:   {},
		dataqueriesapi.APIFieldLength:    {},
		dataqueriesapi.APIFieldMandatory: {},
		dataqueriesapi.APIFieldAfter:     {},
		dataqueriesapi.APIFieldCode:      {},
		dataqueriesapi.APIFieldNewCode:   {},
		dataqueriesapi.APIFieldUnique:    {},
		dataqueriesapi.APIFieldIndexed:   {},
	}

	supportedParametersForDropColumns = map[string]struct{}{
		dataqueriesapi.APIFieldName: {},
	}

	supportedColumnTypes = []string{
		dataqueriesapi.APIFieldTypeString,
		dataqueriesapi.APIFieldTypeNumber,
		dataqueriesapi.APIFieldTypeBoolean,
		dataqueriesapi.APIFieldTypeDecimal,
		dataqueriesapi.APIFieldTypeDate,
		dataqueriesapi.APIFieldTypeDateTime,
		dataqueriesapi.APIFieldTypeText,
		dataqueriesapi.APIFieldTypeJSON,
		dataqueriesapi.APIFieldTypeDropdown,
	}
)

// DatatableCommandFromAPIJSONDeserializer validates datatable create/update
// requests.
type DatatableCommandFromAPIJSONDeserializer struct {
	fromAPIJSONHelper    *FromJSONHelper
	databaseTypeResolver *database.DatabaseTypeResolver
}

func NewDatatableCommandFromAPIJSONDeserializer(
	fromAPIJSONHelper *FromJSONHelper,
	databaseTypeResolver *database.DatabaseTypeResolver,
) *DatatableCommandFromAPIJSONDeserializer {
	return &DatatableCommandFromAPIJSONDeserializer{
		fromAPIJSONHelper:    fromAPIJSONHelper,
		databaseTypeResolver: databaseTypeResolver,
	}
}

func (d *DatatableCommandFromAPIJSONDeserializer) ValidateForCreate(json string) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, supportedParametersForCreate); err != nil {
		return err
	}

	var dataValidationErrors []*coredata.APIParameterError
	baseDataValidator := coredata.NewDataValidatorBuilderWithErrors(dataValidationErrors).Resource("datatable")

	element := d.fromAPIJSONHelper.Parse(json)

	dataTableName := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIParamDatatableName, element)
	baseDataValidator.Reset().Parameter(dataqueriesapi.APIParamDatatableName).Value(dataTableName).NotBlank().
		NotExceedingLengthOf(50).MatchesRegularExpression(DataTableNameRegexPattern)

	appTableName := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIParamAppTableName, element)
	baseDataValidator.Reset().Parameter(dataqueriesapi.APIParamAppTableName).Value(appTableName).NotBlank().
		NotExceedingLengthOf(50).IsOneOfTheseStringValues(entityTablesGetEntityNames())

	entityTable := entityTablesFromEntityName(appTableName)
	if entityTable != nil {
		validateEntitySubType(baseDataValidator, element, *entityTable)
	}

	reservedColumnNames := reservedColumnNamesFor(entityTable)

	multiRow := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIParamMultiRow, element)
	baseDataValidator.Reset().Parameter(dataqueriesapi.APIParamMultiRow).Value(multiRow).IgnoreIfNull().NotBlank().
		IsOneOfTheseValues(true, false)

	columns := d.fromAPIJSONHelper.ExtractJSONArrayNamed(dataqueriesapi.APIParamColumns, element)
	baseDataValidator.Reset().Parameter(dataqueriesapi.APIParamColumns).Value(columns).NotNull().JSONArrayNotEmpty()

	if columns != nil {
		
		columnsSlice, _ := columns.([]interface{})
		for _, column := range columnsSlice {
			if err := d.fromAPIJSONHelper.CheckForUnsupportedParametersObject(column.(map[string]interface{}), supportedParametersForCreateColumns); err != nil {
				return err
			}

			name := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldName, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldName).Value(name).NotBlank().
				IsNotOneOfTheseValues(reservedColumnNames...).MatchesRegularExpression(DataTableColumnNameRegexPattern)

			d.validateType(baseDataValidator, column)

			mandatory := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldMandatory, column)
			unique := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldUnique, column)
			indexed := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldIndexed, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldMandatory).Value(mandatory).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldUnique).Value(unique).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldIndexed).Value(indexed).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)
		}
	}

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (d *DatatableCommandFromAPIJSONDeserializer) ValidateForUpdate(json string) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}
	// Because all parameters are optional, a check to see if at least one
	// parameter has been specified is necessary in order to avoid JSON requests
	// with no parameters
	if !jsonHasAnyParameter(json) {
		return coreexception.NewPlatformDataIntegrityException("error.msg.invalid.request.body.no.parameters",
			"Provided JSON request body does not have any parameters.")
	}

	var typeOfMap map[string]interface{}
	if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, supportedParametersForUpdate); err != nil {
		return err
	}

	var dataValidationErrors []*coredata.APIParameterError
	baseDataValidator := coredata.NewDataValidatorBuilderWithErrors(dataValidationErrors).Resource("datatable")

	element := d.fromAPIJSONHelper.Parse(json)
	appTableName := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIParamAppTableName, element)
	baseDataValidator.Reset().Parameter(dataqueriesapi.APIParamAppTableName).Value(appTableName).IgnoreIfNull().NotBlank().
		IsOneOfTheseStringValues(entityTablesGetEntityNames())

	entityTable := entityTablesFromEntityName(appTableName)
	if entityTable != nil {
		validateEntitySubType(baseDataValidator, element, *entityTable)
	}

	reservedColumnNames := reservedColumnNamesFor(entityTable)

	changeColumns := d.fromAPIJSONHelper.ExtractJSONArrayNamed(dataqueriesapi.APIParamChangeColumns, element)
	baseDataValidator.Reset().Parameter(dataqueriesapi.APIParamChangeColumns).Value(changeColumns).IgnoreIfNull().JSONArrayNotEmpty()

	if changeColumns != nil {
		
		changeColumnsSlice, _ := changeColumns.([]interface{})
		for _, column := range changeColumnsSlice {
			if err := d.fromAPIJSONHelper.CheckForUnsupportedParametersObject(column.(map[string]interface{}), supportedParametersForChangeColumns); err != nil {
				return err
			}

			name := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldName, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldName).Value(name).NotBlank().
				IsNotOneOfTheseValues(reservedColumnNames...).MatchesRegularExpression(DataTableColumnNameRegexPattern)

			newName := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldNewName, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldNewName).Value(newName).IgnoreIfNull().NotBlank().
				NotExceedingLengthOf(50).IsNotOneOfTheseValues(reservedColumnNames...).
				MatchesRegularExpression(DataTableColumnNameRegexPattern)

			if d.fromAPIJSONHelper.ParameterExists(dataqueriesapi.APIFieldLength, column) {
				lengthStr := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldLength, column)
				if lengthStr != nil && (strings.TrimSpace(*lengthStr) == "" || !isNumeric(*lengthStr)) {
					baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldLength).FailWithCode("not.greater.than.zero")
				} else {
					length, _ := strconv.Atoi(*lengthStr)
					baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldLength).Value(length).IgnoreIfNull().NotBlank().
						PositiveAmount()
				}
			}

			code := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldCode, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldCode).Value(code).IgnoreIfNull().NotBlank().
				NotExceedingLengthOf(100).MatchesRegularExpression(DataTableColumnNameRegexPattern)

			newCode := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldNewCode, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldNewCode).Value(newCode).IgnoreIfNull().NotBlank().
				NotExceedingLengthOf(100).MatchesRegularExpression(DataTableColumnNameRegexPattern)

			if isBlank(code) && !isBlank(newCode) {
				baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldCode).Value(code).
					CantBeBlankWhenParameterProvidedIs(dataqueriesapi.APIFieldNewCode, newCode)
			}

			mandatory := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldMandatory, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldMandatory).Value(mandatory).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)

			after := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldAfter, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldAfter).Value(after).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)

			unique := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldUnique, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldUnique).Value(unique).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)

			indexed := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldIndexed, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldIndexed).Value(indexed).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)
		}
	}

	addColumns := d.fromAPIJSONHelper.ExtractJSONArrayNamed(dataqueriesapi.APIParamAddColumns, element)
	baseDataValidator.Reset().Parameter(dataqueriesapi.APIParamAddColumns).Value(addColumns).IgnoreIfNull().JSONArrayNotEmpty()

	if addColumns != nil {
		
		addColumnsSlice, _ := addColumns.([]interface{})
		for _, column := range addColumnsSlice {
			if err := d.fromAPIJSONHelper.CheckForUnsupportedParametersObject(column.(map[string]interface{}), supportedParametersForAddColumns); err != nil {
				return err
			}

			name := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldName, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldName).Value(name).NotBlank().
				IsNotOneOfTheseValues(reservedColumnNames...).MatchesRegularExpression(DataTableColumnNameRegexPattern)

			d.validateType(baseDataValidator, column)

			mandatory := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldMandatory, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldMandatory).Value(mandatory).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)

			after := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldAfter, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldAfter).Value(after).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)

			unique := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldUnique, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldUnique).Value(unique).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)

			indexed := d.fromAPIJSONHelper.ExtractBooleanNamed(dataqueriesapi.APIFieldIndexed, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldIndexed).Value(indexed).IgnoreIfNull().NotBlank().
				IsOneOfTheseValues(true, false)
		}
	}

	dropColumns := d.fromAPIJSONHelper.ExtractJSONArrayNamed(dataqueriesapi.APIParamDropColumns, element)
	baseDataValidator.Reset().Parameter(dataqueriesapi.APIParamDropColumns).Value(dropColumns).IgnoreIfNull().JSONArrayNotEmpty()

	if dropColumns != nil {
		
		dropColumnsSlice, _ := dropColumns.([]interface{})
		for _, column := range dropColumnsSlice {
			if err := d.fromAPIJSONHelper.CheckForUnsupportedParametersObject(column.(map[string]interface{}), supportedParametersForDropColumns); err != nil {
				return err
			}

			name := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldName, column)
			baseDataValidator.Reset().Parameter(dataqueriesapi.APIFieldName).Value(name).NotBlank().
				IsNotOneOfTheseValues(reservedColumnNames...).MatchesRegularExpression(DataTableColumnNameRegexPattern)
		}
	}

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (d *DatatableCommandFromAPIJSONDeserializer) validateType(validator *coredata.DataValidatorBuilder, column interface{}) {
	typeName := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldType, column)
	validator.Reset().Parameter(dataqueriesapi.APIFieldType).Value(typeName).NotBlank().
		IsOneOfTheseStringValues(supportedColumnTypes)
	if typeName == nil {
		return
	}
	jdbcType := mapAPITypeToJDBCType(*typeName, false)
	if jdbcType != nil {
		length := d.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(dataqueriesapi.APIFieldLength, column)
		validator = validator.Reset().Parameter(dataqueriesapi.APIFieldLength).Value(length)
		if jdbcType.HasPrecision(*d.databaseTypeResolver.DatabaseType()) {
			if jdbcType.IsStringType() && length == nil {
				columnName := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldName, column)
				validator.FailWithCodeAndMessage("must.be.provided.when.type.is.String",
					"Column length is required for String columns ("+*columnName+").", *columnName)
			}
			validator.IgnoreIfNull().PositiveAmount()
		} // else, the precision is ignored
	}
	code := d.fromAPIJSONHelper.ExtractStringNamed(dataqueriesapi.APIFieldCode, column)
	if strings.EqualFold(*typeName, dataqueriesapi.APIFieldTypeDropdown) {
		if code != nil {
			validator.Reset().Parameter(dataqueriesapi.APIFieldCode).Value(code).NotBlank().
				MatchesRegularExpression(DataTableNameRegexPattern)
		} else {
			validator.Reset().Parameter(dataqueriesapi.APIFieldCode).Value(code).
				CantBeBlankWhenParameterProvidedIs(dataqueriesapi.APIFieldType, typeName)
		}
	} else {
		validator.Reset().Parameter(dataqueriesapi.APIFieldCode).Value(code).
			MustBeBlankWhenParameterProvided(dataqueriesapi.APIFieldType, typeName)
	}
}

func mapAPITypeToJDBCType(apiType string, fail bool) *JdbcJavaType {
	switch strings.ToLower(apiType) {
	case dataqueriesapi.APIFieldTypeString:
		return jdbcJavaTypeVarchar
	case dataqueriesapi.APIFieldTypeNumber, dataqueriesapi.APIFieldTypeDropdown:
		return jdbcJavaTypeInteger
	case dataqueriesapi.APIFieldTypeBoolean:
		return jdbcJavaTypeBoolean
	case dataqueriesapi.APIFieldTypeDecimal:
		return jdbcJavaTypeDecimal
	case dataqueriesapi.APIFieldTypeDate:
		return jdbcJavaTypeDate
	case dataqueriesapi.APIFieldTypeDateTime:
		return jdbcJavaTypeDateTime
	case dataqueriesapi.APIFieldTypeTimestamp:
		return jdbcJavaTypeTimestamp
	case dataqueriesapi.APIFieldTypeText:
		return jdbcJavaTypeText
	case dataqueriesapi.APIFieldTypeJSON:
		return jdbcJavaTypeJSON
	default:
		if fail {
			panic(coreexception.NewPlatformDataIntegrityException("error.msg.datatable.column.type.invalid",
				"Column type "+apiType+" is not supported."))
		}
		return nil
	}
}

// MapAPITypeToJDBCType maps the API column type to the JDBC type.
func MapAPITypeToJDBCType(apiType string) *JdbcJavaType {
	return mapAPITypeToJDBCType(apiType, true)
}

func validateEntitySubType(baseDataValidator *coredata.DataValidatorBuilder, element interface{}, entityTable EntityTables) {
	if entityTable == entityTablesClient {
		entitySubType := baseDataValidator
		_ = entitySubType
	}
}

func throwExceptionIfValidationWarningsExist(dataValidationErrors []*coredata.APIParameterError) error {
	if len(dataValidationErrors) > 0 {
		return coreexception.NewPlatformAPIDataValidationException(
			"validation.msg.validation.errors.exist", "Validation errors exist.", dataValidationErrors)
	}
	return nil
}

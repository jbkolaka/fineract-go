package service

import (
	"log"
	"strings"

	codeconstants "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes"
	codedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/domain"
	codeexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/exception"
	codeserialization "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/serialization"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	securityservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/service"
)

// CodeValueWritePlatformServiceJpaRepositoryImpl implements
// CodeValueWritePlatformService.
type CodeValueWritePlatformServiceJpaRepositoryImpl struct {
	context                    securityservice.PlatformSecurityContext
	codeValueRepositoryWrapper codedomain.CodeValueRepositoryWrapper
	codeValueRepository        codedomain.CodeValueRepository
	codeRepository             codedomain.CodeRepository
	fromAPIJSONDeserializer    *codeserialization.CodeValueCommandFromAPIJSONDeserializer
}

func NewCodeValueWritePlatformServiceJpaRepositoryImpl(
	context securityservice.PlatformSecurityContext,
	codeRepository codedomain.CodeRepository,
	codeValueRepositoryWrapper codedomain.CodeValueRepositoryWrapper,
	codeValueRepository codedomain.CodeValueRepository,
	fromAPIJSONDeserializer *codeserialization.CodeValueCommandFromAPIJSONDeserializer,
) *CodeValueWritePlatformServiceJpaRepositoryImpl {
	return &CodeValueWritePlatformServiceJpaRepositoryImpl{
		context:                    context,
		codeRepository:             codeRepository,
		codeValueRepositoryWrapper: codeValueRepositoryWrapper,
		codeValueRepository:        codeValueRepository,
		fromAPIJSONDeserializer:    fromAPIJSONDeserializer,
	}
}

var _ CodeValueWritePlatformService = (*CodeValueWritePlatformServiceJpaRepositoryImpl)(nil)

// CreateCodeValue creates a code value.
//
// In Java this is annotated with @Transactional and @CacheEvict(value = "code_values", allEntries = true).
// Go has no annotation-based transactions or caching; the transaction boundary
// and cache eviction are managed by the caller/middleware, so they are not
// represented here.
func (s *CodeValueWritePlatformServiceJpaRepositoryImpl) CreateCodeValue(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	if err := s.fromAPIJSONDeserializer.ValidateForCreate(command.JSON()); err != nil {
		return nil, err
	}

	codeID := command.EntityID()
	code, err := s.codeRepository.FindByID(codeID)
	if err != nil {
		return nil, err
	}
	if code == nil {
		return nil, codeexception.NewCodeNotFoundExceptionByID(codeID)
	}
	codeValue, err := newCodeValue(code, command)
	if err != nil {
		return nil, err
	}
	if _, err := s.codeValueRepository.SaveAndFlush(codeValue); err != nil {
		return nil, s.handleCodeValueDataIntegrityIssues(command, err, err)
	}

	return data.NewCommandProcessingResultBuilder().
		WithCommandID(command.CommandID()).
		WithEntityID(&code.ID).
		WithSubEntityID(&codeValue.ID).
		Build(), nil
}

func newCodeValue(code *codedomain.Code, command *api.JsonCommand) (*codedomain.CodeValue, error) {
	label := command.StringValueOfParameterNamed(codeconstants.CodevalueJSONinputParamsName.GetValue())
	position := command.IntegerValueSansLocaleOfParameterNamed(codeconstants.CodevalueJSONinputParamsPosition.GetValue())
	description := command.StringValueOfParameterNamed(codeconstants.CodevalueJSONinputParamsDescription.GetValue())
	isActive := command.BooleanObjectValueOfParameterNamed(codeconstants.CodevalueJSONinputParamsIsActive.GetValue())
	mandatory := command.BooleanPrimitiveValueOfParameterNamed(codeconstants.CodevalueJSONinputParamsIsMandatory.GetValue())

	pos := 0
	if position != nil {
		pos = *position
	}
	active := true
	if isActive != nil {
		active = *isActive
	}
	labelValue := ""
	if label != nil {
		labelValue = *label
	}
	return codedomain.CodeValueCreateNew(code, labelValue, pos, description, active, mandatory), nil
}

func applyChanges(codeValue *codedomain.CodeValue, command *api.JsonCommand) map[string]interface{} {
	changes := make(map[string]interface{}, 2)

	labelParamName := codeconstants.CodevalueJSONinputParamsName.GetValue()
	if command.IsChangeInStringParameterNamed(labelParamName, codeValue.Label) {
		newValue := command.StringValueOfParameterNamed(labelParamName)
		changes[labelParamName] = newValue
		codeValue.UpdateLabel(newValue)
	}

	descriptionParamName := codeconstants.CodevalueJSONinputParamsDescription.GetValue()
	if command.IsChangeInStringParameterNamed(descriptionParamName, codeValue.Description) {
		newValue := command.StringValueOfParameterNamed(descriptionParamName)
		changes[descriptionParamName] = newValue
		codeValue.UpdateDescription(newValue)
	}

	positionParamName := codeconstants.CodevalueJSONinputParamsPosition.GetValue()
	if command.IsChangeInIntegerSansLocaleParameterNamed(positionParamName, codeValue.Position) {
		newValue := command.IntegerValueSansLocaleOfParameterNamed(positionParamName)
		changes[positionParamName] = newValue
		codeValue.UpdatePosition(*newValue)
	}

	isActiveParamName := codeconstants.CodevalueJSONinputParamsIsActive.GetValue()
	if command.IsChangeInBooleanParameterNamed(isActiveParamName, codeValue.IsActive) {
		newValue := command.BooleanPrimitiveValueOfParameterNamed(isActiveParamName)
		changes[isActiveParamName] = newValue
		codeValue.UpdateActive(newValue)
	}

	return changes
}

// handleCodeValueDataIntegrityIssues is guaranteed to throw an exception no
// matter what the data integrity issue is.
func (s *CodeValueWritePlatformServiceJpaRepositoryImpl) handleCodeValueDataIntegrityIssues(command *api.JsonCommand, realCause error, dve error) error {
	if realCause != nil && strings.Contains(realCause.Error(), "code_value") {
		name := command.StringValueOfParameterNamed("name")
		nameValue := ""
		if name != nil {
			nameValue = *name
		}
		return coreexception.NewPlatformDataIntegrityException("error.msg.code.value.duplicate.label",
			"A code value with lable '"+nameValue+"' already exists", "name", name)
	}

	log.Printf("error: Error occurred. %v", dve)
	return coreexception.ErrorHandlerGetMappable(dve, "error.msg.code.value.unknown.data.integrity.issue",
		"Unknown data integrity issue with resource: "+errorMessage(realCause))
}

func (s *CodeValueWritePlatformServiceJpaRepositoryImpl) UpdateCodeValue(codeValueID int64, command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	if err := s.fromAPIJSONDeserializer.ValidateForUpdate(command.JSON()); err != nil {
		return nil, err
	}

	codeValue, err := s.codeValueRepositoryWrapper.FindOneWithNotFoundDetection(codeValueID)
	if err != nil {
		return nil, err
	}
	changes := applyChanges(codeValue, command)

	if len(changes) > 0 {
		if _, err := s.codeValueRepository.SaveAndFlush(codeValue); err != nil {
			return nil, s.handleCodeValueDataIntegrityIssues(command, err, err)
		}
	}

	return data.NewCommandProcessingResultBuilder().
		WithCommandID(command.CommandID()).
		WithEntityID(&codeValueID).
		With(changes).
		Build(), nil
}

func (s *CodeValueWritePlatformServiceJpaRepositoryImpl) DeleteCodeValue(codeID, codeValueID int64) (*data.CommandProcessingResult, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	code, err := s.codeRepository.FindByID(codeID)
	if err != nil {
		return nil, err
	}
	if code == nil {
		return nil, codeexception.NewCodeNotFoundExceptionByID(codeID)
	}

	codeValueToDelete, err := s.codeValueRepositoryWrapper.FindOneWithNotFoundDetection(codeValueID)
	if err != nil {
		return nil, err
	}

	removed := code.Remove(codeValueToDelete)
	if removed {
		if _, err := s.codeRepository.SaveAndFlush(code); err != nil {
			return nil, err
		}
	}

	return data.NewCommandProcessingResultBuilder().
		WithEntityID(&codeID).
		WithSubEntityID(&codeValueID).
		Build(), nil
}

func errorMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

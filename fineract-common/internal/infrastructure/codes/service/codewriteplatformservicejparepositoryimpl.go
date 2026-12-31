package service

import (
	"log"
	"strconv"
	"strings"

	codedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/domain"
	codeexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/exception"
	codeserialization "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/serialization"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	securityservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/service"
)

// CodeWritePlatformServiceJpaRepositoryImpl implements CodeWritePlatformService.
type CodeWritePlatformServiceJpaRepositoryImpl struct {
	context                 securityservice.PlatformSecurityContext
	codeRepository          codedomain.CodeRepository
	fromAPIJSONDeserializer *codeserialization.CodeCommandFromAPIJSONDeserializer
}

const nameParamName = "name"

func NewCodeWritePlatformServiceJpaRepositoryImpl(
	context securityservice.PlatformSecurityContext,
	codeRepository codedomain.CodeRepository,
	fromAPIJSONDeserializer *codeserialization.CodeCommandFromAPIJSONDeserializer,
) *CodeWritePlatformServiceJpaRepositoryImpl {
	return &CodeWritePlatformServiceJpaRepositoryImpl{
		context:                 context,
		codeRepository:          codeRepository,
		fromAPIJSONDeserializer: fromAPIJSONDeserializer,
	}
}

var _ CodeWritePlatformService = (*CodeWritePlatformServiceJpaRepositoryImpl)(nil)

func (s *CodeWritePlatformServiceJpaRepositoryImpl) CreateCode(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	if err := s.fromAPIJSONDeserializer.ValidateForCreate(command.JSON()); err != nil {
		return nil, err
	}

	name := command.StringValueOfParameterNamed(nameParamName)
	nameValue := ""
	if name != nil {
		nameValue = *name
	}
	code := codedomain.CodeCreateNew(nameValue)
	if _, err := s.codeRepository.SaveAndFlush(code); err != nil {
		return nil, s.handleCodeDataIntegrityIssues(command, err, err)
	}

	return data.NewCommandProcessingResultBuilder().
		WithCommandID(command.CommandID()).
		WithEntityID(&code.ID).
		Build(), nil
}

func (s *CodeWritePlatformServiceJpaRepositoryImpl) UpdateCode(codeID int64, command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	if err := s.fromAPIJSONDeserializer.ValidateForUpdate(command.JSON()); err != nil {
		return nil, err
	}

	code, err := s.retrieveCodeBy(codeID)
	if err != nil {
		return nil, err
	}
	if code.SystemDefined {
		return nil, codeexception.NewSystemDefinedCodeCannotBeChangedException()
	}

	changes := make(map[string]interface{}, 1)
	if command.IsChangeInStringParameterNamed(nameParamName, code.Name) {
		newValue := command.StringValueOfParameterNamed(nameParamName)
		changes[nameParamName] = newValue
		code.UpdateName(newValue)
	}

	if len(changes) > 0 {
		if _, err := s.codeRepository.SaveAndFlush(code); err != nil {
			return nil, s.handleCodeDataIntegrityIssues(command, err, err)
		}
	}

	return data.NewCommandProcessingResultBuilder().
		WithCommandID(command.CommandID()).
		WithEntityID(&codeID).
		With(changes).
		Build(), nil
}

func (s *CodeWritePlatformServiceJpaRepositoryImpl) DeleteCode(codeID int64) (*data.CommandProcessingResult, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	code, err := s.retrieveCodeBy(codeID)
	if err != nil {
		return nil, err
	}
	if code.SystemDefined {
		return nil, codeexception.NewSystemDefinedCodeCannotBeChangedException()
	}

	if err := s.codeRepository.Delete(code); err != nil {
		return nil, coreexception.ErrorHandlerGetMappable(err, "error.msg.cund.unknown.data.integrity.issue",
			"Unknown data integrity issue with resource: "+err.Error())
	}
	if err := s.codeRepository.Flush(); err != nil {
		return nil, err
	}
	return data.NewCommandProcessingResultBuilder().
		WithEntityID(&codeID).
		Build(), nil
}

func (s *CodeWritePlatformServiceJpaRepositoryImpl) retrieveCodeBy(codeID int64) (*codedomain.Code, error) {
	code, err := s.codeRepository.FindByID(codeID)
	if err != nil {
		return nil, err
	}
	if code == nil {
		return nil, codeexception.NewCodeNotFoundExceptionByName(strconv.FormatInt(codeID, 10))
	}
	return code, nil
}

// handleCodeDataIntegrityIssues is guaranteed to throw an exception no matter
// what the data integrity issue is.
func (s *CodeWritePlatformServiceJpaRepositoryImpl) handleCodeDataIntegrityIssues(command *api.JsonCommand, realCause error, dve error) error {
	if realCause != nil && strings.Contains(realCause.Error(), "code_name") {
		name := command.StringValueOfParameterNamed("name")
		nameValue := ""
		if name != nil {
			nameValue = *name
		}
		return coreexception.NewPlatformDataIntegrityException("error.msg.code.duplicate.name", "A code with name '"+nameValue+"' already exists",
			"name", name)
	}

	log.Printf("error: Error occurred. %v", dve)
	return coreexception.ErrorHandlerGetMappable(dve, "error.msg.cund.unknown.data.integrity.issue",
		"Unknown data integrity issue with resource: "+errorMessage(realCause))
}

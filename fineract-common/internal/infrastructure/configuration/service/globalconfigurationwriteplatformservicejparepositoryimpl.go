package service

import (
	"log"

	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	securityservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/service"
)

// GlobalConfigurationWritePlatformServiceJpaRepositoryImpl implements
// GlobalConfigurationWritePlatformService.
type GlobalConfigurationWritePlatformServiceJpaRepositoryImpl struct {
	context                                  securityservice.PlatformSecurityContext
	repository                               *configurationdomain.GlobalConfigurationRepositoryWrapper
	globalConfigurationDataValidator         *configurationdata.GlobalConfigurationDataValidator
	configurationDomainService               configurationdomain.ConfigurationDomainService
	globalConfigurationPropertyUpdateService *GlobalConfigurationPropertyUpdateService
}

func NewGlobalConfigurationWritePlatformServiceJpaRepositoryImpl(
	context securityservice.PlatformSecurityContext,
	repository *configurationdomain.GlobalConfigurationRepositoryWrapper,
	globalConfigurationDataValidator *configurationdata.GlobalConfigurationDataValidator,
	configurationDomainService configurationdomain.ConfigurationDomainService,
	globalConfigurationPropertyUpdateService *GlobalConfigurationPropertyUpdateService,
) *GlobalConfigurationWritePlatformServiceJpaRepositoryImpl {
	return &GlobalConfigurationWritePlatformServiceJpaRepositoryImpl{
		context:                                  context,
		repository:                               repository,
		globalConfigurationDataValidator:         globalConfigurationDataValidator,
		configurationDomainService:               configurationDomainService,
		globalConfigurationPropertyUpdateService: globalConfigurationPropertyUpdateService,
	}
}

var _ GlobalConfigurationWritePlatformService = (*GlobalConfigurationWritePlatformServiceJpaRepositoryImpl)(nil)

func (s *GlobalConfigurationWritePlatformServiceJpaRepositoryImpl) Update(configID int64, command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if err := s.globalConfigurationDataValidator.ValidateForUpdate(command); err != nil {
		return nil, err
	}

	configItemForUpdate, err := s.repository.FindOneWithNotFoundDetection(configID)
	if err != nil {
		return nil, err
	}

	changes, err := s.globalConfigurationPropertyUpdateService.Update(configItemForUpdate, command)
	if err != nil {
		return nil, err
	}

	if len(changes) > 0 {
		if err := s.configurationDomainService.RemoveGlobalConfigurationPropertyDataFromCache(); err != nil {
			return nil, err
		}
		if err := s.repository.Save(configItemForUpdate); err != nil {
			return nil, err
		}
	}

	return data.NewCommandProcessingResultBuilder().
		WithCommandID(command.CommandID()).
		WithEntityID(&configID).
		With(changes).
		Build(), nil
}

func (s *GlobalConfigurationWritePlatformServiceJpaRepositoryImpl) AddSurveyConfig(name string) error {
	ppi := configurationdomain.GlobalConfigurationPropertyNewSurveyConfiguration(name)
	if err := s.repository.Save(ppi); err != nil {
		return err
	}
	// The cached snapshot of all properties must not outlive a newly created one.
	return s.repository.RemoveFromCache()
}

// handleDataIntegrityIssues is guaranteed to throw an exception no matter what
// the data integrity issue is.
func (s *GlobalConfigurationWritePlatformServiceJpaRepositoryImpl) handleDataIntegrityIssues(realCause error, dve error) error {
	log.Printf("error: Error occurred. %v", dve)
	return coreexception.ErrorHandlerGetMappable(dve, "error.msg.globalConfiguration.unknown.data.integrity.issue",
		"Unknown data integrity issue with resource: "+errorMessage(realCause))
}

func errorMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

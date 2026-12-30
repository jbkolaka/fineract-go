package service

import (
	configurationexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	"github.com/jbkolaka/fineract-go/fineract-common/query"
)

// ExternalServicesReadPlatformServiceImpl implements ExternalServicesReadPlatformService.
type ExternalServicesReadPlatformServiceImpl struct {
	queryFactory *query.SQLQueryFactory
}

func NewExternalServicesReadPlatformServiceImpl(queryFactory *query.SQLQueryFactory) *ExternalServicesReadPlatformServiceImpl {
	return &ExternalServicesReadPlatformServiceImpl{queryFactory: queryFactory}
}

var _ ExternalServicesReadPlatformService = (*ExternalServicesReadPlatformServiceImpl)(nil)

func (s *ExternalServicesReadPlatformServiceImpl) GetExternalServiceDetailsByServiceName(serviceName string) (*configurationdata.ExternalServicesData, error) {
	var serviceNameToUse string
	switch serviceName {
	case "S3":
		serviceNameToUse = S3ServiceName
	case "SMTP":
		serviceNameToUse = SMTPServiceName
	case "SMS":
		serviceNameToUse = SMSServiceName
	case "NOTIFICATION":
		serviceNameToUse = NotificationServiceName
	default:
		return nil, configurationexception.NewExternalServiceConfigurationNotFoundExceptionByServiceName(serviceName)
	}

	services, err := s.queryFactory.Select(query.CExternalService.ID, query.CExternalService.Name).
		From(query.CExternalService).
		Where(query.CExternalService.Name.Eq(serviceNameToUse)).Fetch()
	if err != nil {
		return nil, err
	}
	if len(services) == 0 {
		return configurationdata.NewExternalServicesData(nil, ""), nil
	}
	last := services[len(services)-1]
	id, _ := last.Get(query.CExternalService.ID).(int64)
	name, _ := last.Get(query.CExternalService.Name).(string)
	return configurationdata.NewExternalServicesData(&id, name), nil
}

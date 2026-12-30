package service

import (
	"time"
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
	datatableapi "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/datatable/api"
	securityservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/service"
	q "github.com/jbkolaka/fineract-go/fineract-common/query"
)

// ConfigurationReadPlatformServiceImpl implements ConfigurationReadPlatformService.
type ConfigurationReadPlatformServiceImpl struct {
	context                        securityservice.PlatformSecurityContext
	configurationRepositoryWrapper *configurationdomain.GlobalConfigurationRepositoryWrapper
	queryFactory                   *q.SQLQueryFactory
}

func NewConfigurationReadPlatformServiceImpl(
	context securityservice.PlatformSecurityContext,
	configurationRepositoryWrapper *configurationdomain.GlobalConfigurationRepositoryWrapper,
	queryFactory *q.SQLQueryFactory,
) *ConfigurationReadPlatformServiceImpl {
	return &ConfigurationReadPlatformServiceImpl{
		context:                        context,
		configurationRepositoryWrapper: configurationRepositoryWrapper,
		queryFactory:                   queryFactory,
	}
}

var _ ConfigurationReadPlatformService = (*ConfigurationReadPlatformServiceImpl)(nil)

func (s *ConfigurationReadPlatformServiceImpl) RetrieveGlobalConfiguration(survey bool) (*configurationdata.GlobalConfigurationData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	sel := s.queryFactory.
		Select(q.CConfiguration.ID, q.CConfiguration.Name, q.CConfiguration.Enabled, q.CConfiguration.Value,
			q.CConfiguration.DateValue, q.CConfiguration.Description, q.CConfiguration.StringValue, q.CConfiguration.IsTrapDoor).
		From(q.CConfiguration)

	if survey {
		sel = sel.Join(q.XRegisteredTable).On(q.XRegisteredTable.RegisteredTableName.Eq(q.CConfiguration.Name)).
			Where(q.XRegisteredTable.Category.Eq(datatableapi.CategoryPPI))
	}

	rows, err := sel.OrderBy(q.CConfiguration.ID.Asc()).Fetch()
	if err != nil {
		return nil, err
	}
	globalConfiguration := make([]*configurationdata.GlobalConfigurationPropertyData, 0, len(rows))
	for _, row := range rows {
		globalConfiguration = append(globalConfiguration, s.toData(row))
	}

	return configurationdata.NewGlobalConfigurationData(globalConfiguration), nil
}

func (s *ConfigurationReadPlatformServiceImpl) RetrieveGlobalConfigurationByName(name string) (*configurationdata.GlobalConfigurationPropertyData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	return s.configurationRepositoryWrapper.FindOneByNameWithNotFoundDetection(name)
}

func (s *ConfigurationReadPlatformServiceImpl) RetrieveGlobalConfigurationByID(configID int64) (*configurationdata.GlobalConfigurationPropertyData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	globalConfigurationProperty, err := s.configurationRepositoryWrapper.FindOneWithNotFoundDetection(configID)
	if err != nil {
		return nil, err
	}

	return globalConfigurationProperty.ToData(), nil
}

func (s *ConfigurationReadPlatformServiceImpl) toData(row q.Tuple) *configurationdata.GlobalConfigurationPropertyData {
	value := row.Get(q.CConfiguration.Value)
	dateValue := row.Get(q.CConfiguration.DateValue)
	name := row.Get(q.CConfiguration.Name).(string)
	enabled := row.Get(q.CConfiguration.Enabled).(bool)
	id := row.Get(q.CConfiguration.ID).(int64)
	description := row.Get(q.CConfiguration.Description).(string)
	stringValue := row.Get(q.CConfiguration.StringValue).(string)
	trapDoor := row.Get(q.CConfiguration.IsTrapDoor).(bool)
	data := configurationdata.NewGlobalConfigurationPropertyData().
		SetName(name).
		SetEnabled(enabled).
		SetID(id).
		SetDescription(description).
		SetTrapDoor(trapDoor).
		SetStringValue(stringValue)
	if v, ok := value.(*int64); ok {
		data.SetValue(v)
	}
	if d, ok := dateValue.(*time.Time); ok {
		data.SetDateValue(d)
	}
	return configurationdomain.WithAllowedValues(data)
}

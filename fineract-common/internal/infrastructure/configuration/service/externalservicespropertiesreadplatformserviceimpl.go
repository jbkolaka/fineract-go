package service

import (
	"strconv"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	configurationexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	gcmdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/gcm/domain"
	smsdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/sms/data"
	"github.com/jbkolaka/fineract-go/fineract-common/query"
)

// ExternalServicesPropertiesReadPlatformServiceImpl implements
// ExternalServicesPropertiesReadPlatformService.
type ExternalServicesPropertiesReadPlatformServiceImpl struct {
	jdbcTemplate *service.JDBCTemplate
	queryFactory *query.SQLQueryFactory
	esp          *query.QCExternalServiceProperties
	es           *query.QCExternalService
}

func NewExternalServicesPropertiesReadPlatformServiceImpl(
	jdbcTemplate *service.JDBCTemplate,
	queryFactory *query.SQLQueryFactory,
) *ExternalServicesPropertiesReadPlatformServiceImpl {
	return &ExternalServicesPropertiesReadPlatformServiceImpl{
		jdbcTemplate: jdbcTemplate,
		queryFactory: queryFactory,
		esp:          query.NewQCExternalServiceProperties("esp"),
		es:           query.NewQCExternalService("es"),
	}
}

var _ ExternalServicesPropertiesReadPlatformService = (*ExternalServicesPropertiesReadPlatformServiceImpl)(nil)

func (s *ExternalServicesPropertiesReadPlatformServiceImpl) GetS3Credentials() (*configurationdata.S3CredentialsData, error) {
	rows, err := s.queryFactory.Select(s.esp.Name, s.esp.Value).From(s.esp).InnerJoin(s.es).On(s.esp.ExternalServiceID.Eq(s.es.ID)).
		Where(s.es.Name.Eq(S3ServiceName)).Fetch()
	if err != nil {
		return nil, err
	}

	s3CredentialsData := &configurationdata.S3CredentialsData{}
	for _, t := range rows {
		name := t.Get(s.esp.Name).(string)
		value := t.Get(s.esp.Value).(string)
		if strings.EqualFold(S3AccessKey, name) {
			s3CredentialsData.AccessKey = value
		} else if strings.EqualFold(S3BucketName, name) {
			s3CredentialsData.BucketName = value
		} else if strings.EqualFold(S3SecretKey, name) {
			s3CredentialsData.SecretKey = value
		}
	}
	return s3CredentialsData, nil
}

func (s *ExternalServicesPropertiesReadPlatformServiceImpl) GetSMTPCredentials() (*configurationdata.SMTPCredentialsData, error) {
	rows, err := s.queryFactory.Select(s.esp.Name, s.esp.Value).From(s.esp).InnerJoin(s.es).On(s.esp.ExternalServiceID.Eq(s.es.ID)).
		Where(s.es.Name.Eq(SMTPServiceName)).Fetch()
	if err != nil {
		return nil, err
	}

	smtpCredentialsData := configurationdata.NewSMTPCredentialsData().SetPort("587")
	for _, t := range rows {
		name := t.Get(s.esp.Name).(string)
		value := t.Get(s.esp.Value).(string)
		switch {
		case strings.EqualFold(SMTPUsername, name):
			smtpCredentialsData.Username = value
		case strings.EqualFold(SMTPPassword, name):
			smtpCredentialsData.Password = value
		case strings.EqualFold(SMTPHost, name):
			smtpCredentialsData.Host = value
		case strings.EqualFold(SMTPUseTLS, name):
			smtpCredentialsData.UseTLS = strings.EqualFold(value, "true")
		case strings.EqualFold(SMTPFromEmail, name):
			smtpCredentialsData.FromEmail = &value
		case strings.EqualFold(SMTPFromName, name):
			smtpCredentialsData.FromName = &value
		case strings.EqualFold(SMTPPort, name):
			smtpCredentialsData.Port = value
		}
	}

	return smtpCredentialsData, nil
}

func (s *ExternalServicesPropertiesReadPlatformServiceImpl) GetSMSGateway() (*smsdata.MessageGatewayConfigurationData, error) {
	rows, err := s.queryFactory.Select(s.esp.Name, s.esp.Value).From(s.esp).InnerJoin(s.es).On(s.esp.ExternalServiceID.Eq(s.es.ID)).
		Where(s.es.Name.Eq(SMSServiceName)).Fetch()
	if err != nil {
		return nil, err
	}

	var host *string
	port := 9191
	var endPoint *string
	var tenantAppKey *string
	for _, row := range rows {
		name := row.Get(s.esp.Name).(string)
		value := row.Get(s.esp.Value).(string)
		switch {
		case strings.EqualFold(SMSHost, name):
			host = &value
		case strings.EqualFold(SMSPort, name):
			if value == "" {
				port = 0
			} else {
				p, err := strconv.Atoi(strings.TrimSpace(value))
				if err != nil {
					return nil, err
				}
				port = p
			}
		case strings.EqualFold(SMSEndPoint, name):
			endPoint = &value
		case strings.EqualFold(SMSTenantAppKey, name):
			tenantAppKey = &value
		}
	}
	return smsdata.NewMessageGatewayConfigurationData(host, port, endPoint, tenantAppKey), nil
}

func (s *ExternalServicesPropertiesReadPlatformServiceImpl) RetrieveOne(serviceName string) ([]*configurationdata.ExternalServicesPropertiesData, error) {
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
	sql := "SELECT esp.name, esp.value FROM c_external_service_properties esp inner join c_external_service es on esp.external_service_id = es.id where es.name = '" + serviceNameToUse + "'"
	return s.jdbcTemplate.Query(sql, externalServiceMapper)
}

func (s *ExternalServicesPropertiesReadPlatformServiceImpl) GetNotificationConfiguration() (*gcmdomain.NotificationConfigurationData, error) {
	rows, err := s.queryFactory.Select(s.esp.Name, s.esp.Value).From(s.esp).InnerJoin(s.es).On(s.esp.ExternalServiceID.Eq(s.es.ID)).
		Where(s.es.Name.Eq(NotificationServiceName)).Fetch()
	if err != nil {
		return nil, err
	}

	var serverKey, gcmEndPoint, fcmEndPoint *string
	for _, t := range rows {
		name := t.Get(s.esp.Name).(string)
		value := t.Get(s.esp.Value).(string)
		if strings.EqualFold(NotificationServerKey, name) {
			serverKey = &value
		} else if strings.EqualFold(NotificationGCMEndPoint, name) {
			gcmEndPoint = &value
		} else if strings.EqualFold(NotificationFCMEndPoint, name) {
			fcmEndPoint = &value
		}
	}
	return gcmdomain.NewNotificationConfigurationData().SetServerKey(serverKey).SetGCMEndPoint(gcmEndPoint).SetFCMEndPoint(fcmEndPoint), nil
}

func externalServiceMapper(rs service.ResultSet, rowNum int) (*configurationdata.ExternalServicesPropertiesData, error) {
	name := rs.GetString("name")
	value := rs.GetString("value")
	// Secrets (passwords, keys, tokens) must not be sent back
	if value != "" && isSecretProperty(name) {
		value = service.MaskValue(value)
	}
	return configurationdata.NewExternalServicesPropertiesData(name, value), nil
}

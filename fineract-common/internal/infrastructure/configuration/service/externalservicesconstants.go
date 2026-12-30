package service

const (
	S3ServiceName = "S3"
	S3BucketName  = "s3_bucket_name"
	S3AccessKey   = "s3_access_key"
	S3SecretKey   = "s3_secret_key"

	SMTPServiceName = "SMTP_Email_Account"
	SMTPUsername    = "username"
	SMTPPassword    = "password"
	SMTPHost        = "host"
	SMTPPort        = "port"
	SMTPUseTLS      = "useTLS"
	SMTPFromEmail   = "fromEmail"
	SMTPFromName    = "fromName"

	SMSServiceName  = "MESSAGE_GATEWAY"
	SMSHost         = "host_name"
	SMSPort         = "port_number"
	SMSEndPoint     = "end_point"
	SMSTenantAppKey = "tenant_app_key"

	NotificationServiceName = "NOTIFICATION"
	NotificationServerKey   = "server_key"
	NotificationGCMEndPoint = "gcm_end_point"
	NotificationFCMEndPoint = "fcm_end_point"
)

// SMTPJSONinputParams enumerates the JSON input parameters for SMTP.
type SMTPJSONinputParams struct {
	value string
}

var (
	SMTPJSONinputParamsUsername  = SMTPJSONinputParams{value: "username"}
	SMTPJSONinputParamsPassword  = SMTPJSONinputParams{value: "password"}
	SMTPJSONinputParamsHost      = SMTPJSONinputParams{value: "host"}
	SMTPJSONinputParamsPort      = SMTPJSONinputParams{value: "port"}
	SMTPJSONinputParamsUseTLS    = SMTPJSONinputParams{value: "useTLS"}
	SMTPJSONinputParamsFromEmail = SMTPJSONinputParams{value: "fromEmail"}
	SMTPJSONinputParamsFromName  = SMTPJSONinputParams{value: "fromName"}
)

var allSMTPJSONinputParams = []SMTPJSONinputParams{
	SMTPJSONinputParamsUsername, SMTPJSONinputParamsPassword, SMTPJSONinputParamsHost, SMTPJSONinputParamsPort,
	SMTPJSONinputParamsUseTLS, SMTPJSONinputParamsFromEmail, SMTPJSONinputParamsFromName,
}

func (p SMTPJSONinputParams) GetValue() string { return p.value }

func SMTPJSONinputParamsGetAllValues() map[string]struct{} {
	values := make(map[string]struct{}, len(allSMTPJSONinputParams))
	for _, p := range allSMTPJSONinputParams {
		values[p.value] = struct{}{}
	}
	return values
}

// SMSJSONinputParams enumerates the JSON input parameters for SMS.
type SMSJSONinputParams struct {
	value string
}

var (
	SMSJSONinputParamsHostName     = SMSJSONinputParams{value: "host_name"}
	SMSJSONinputParamsPort         = SMSJSONinputParams{value: "port_number"}
	SMSJSONinputParamsEndPoint     = SMSJSONinputParams{value: "end_point"}
	SMSJSONinputParamsTenantAppKey = SMSJSONinputParams{value: "tenant_app_key"}
)

var allSMSJSONinputParams = []SMSJSONinputParams{
	SMSJSONinputParamsHostName, SMSJSONinputParamsPort, SMSJSONinputParamsEndPoint, SMSJSONinputParamsTenantAppKey,
}

func (p SMSJSONinputParams) GetValue() string { return p.value }

func SMSJSONinputParamsGetAllValues() map[string]struct{} {
	values := make(map[string]struct{}, len(allSMSJSONinputParams))
	for _, p := range allSMSJSONinputParams {
		values[p.value] = struct{}{}
	}
	return values
}

// S3JSONinputParams enumerates the JSON input parameters for S3.
type S3JSONinputParams struct {
	value string
}

var (
	S3JSONinputParamsAccessKey  = S3JSONinputParams{value: "s3_access_key"}
	S3JSONinputParamsBucketName = S3JSONinputParams{value: "s3_bucket_name"}
	S3JSONinputParamsSecretKey  = S3JSONinputParams{value: "s3_secret_key"}
)

var allS3JSONinputParams = []S3JSONinputParams{
	S3JSONinputParamsAccessKey, S3JSONinputParamsBucketName, S3JSONinputParamsSecretKey,
}

func (p S3JSONinputParams) GetValue() string { return p.value }

func S3JSONinputParamsGetAllValues() map[string]struct{} {
	values := make(map[string]struct{}, len(allS3JSONinputParams))
	for _, p := range allS3JSONinputParams {
		values[p.value] = struct{}{}
	}
	return values
}

// NotificationJSONinputParams enumerates the JSON input parameters for notifications.
type NotificationJSONinputParams struct {
	value string
}

var (
	NotificationJSONinputParamsServerKey   = NotificationJSONinputParams{value: "server_key"}
	NotificationJSONinputParamsGCMEndPoint = NotificationJSONinputParams{value: "gcm_end_point"}
	NotificationJSONinputParamsFCMEndPoint = NotificationJSONinputParams{value: "fcm_end_point"}
)

var allNotificationJSONinputParams = []NotificationJSONinputParams{
	NotificationJSONinputParamsServerKey, NotificationJSONinputParamsGCMEndPoint, NotificationJSONinputParamsFCMEndPoint,
}

func (p NotificationJSONinputParams) GetValue() string { return p.value }

func NotificationJSONinputParamsGetAllValues() map[string]struct{} {
	values := make(map[string]struct{}, len(allNotificationJSONinputParams))
	for _, p := range allNotificationJSONinputParams {
		values[p.value] = struct{}{}
	}
	return values
}

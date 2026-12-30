package data

// MessageGatewayConfigurationData holds the SMS gateway configuration.
type MessageGatewayConfigurationData struct {
	Tenant       *string
	Host         *string
	Port         int
	EndPoint     *string
	ServerKey    *string
	GcmEndPoint  *string
	FcmEndPoint  *string
	IsSMS        bool
	TenantAppKey *string
}

func NewMessageGatewayConfigurationData(host *string, port int, endPoint, tenantAppKey *string) *MessageGatewayConfigurationData {
	return &MessageGatewayConfigurationData{Host: host, Port: port, EndPoint: endPoint, TenantAppKey: tenantAppKey}
}

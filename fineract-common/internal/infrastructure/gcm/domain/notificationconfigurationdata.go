package domain

// NotificationConfigurationData holds the notification configuration.
type NotificationConfigurationData struct {
	ServerKey   *string
	GcmEndPoint *string
	FcmEndPoint *string
}

func NewNotificationConfigurationData() *NotificationConfigurationData {
	return &NotificationConfigurationData{}
}

func (d *NotificationConfigurationData) SetServerKey(serverKey *string) *NotificationConfigurationData {
	d.ServerKey = serverKey
	return d
}

func (d *NotificationConfigurationData) SetGcmEndPoint(gcmEndPoint *string) *NotificationConfigurationData {
	d.GcmEndPoint = gcmEndPoint
	return d
}

func (d *NotificationConfigurationData) SetFcmEndPoint(fcmEndPoint *string) *NotificationConfigurationData {
	d.FcmEndPoint = fcmEndPoint
	return d
}

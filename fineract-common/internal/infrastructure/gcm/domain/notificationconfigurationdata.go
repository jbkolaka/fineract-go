package domain

type NotificationConfigurationData struct {
	ID          *int64  `json:"id,omitempty"`
	ServerKey   *string `json:"serverKey,omitempty"`
	GCMEndPoint *string `json:"gcmEndPoint,omitempty"`
	FCMEndPoint *string `json:"fcmEndPoint,omitempty"`
}

func NewNotificationConfigurationData() *NotificationConfigurationData {
	return &NotificationConfigurationData{}
}

func (d *NotificationConfigurationData) SetID(id *int64) *NotificationConfigurationData {
	d.ID = id
	return d
}

func (d *NotificationConfigurationData) SetServerKey(serverKey *string) *NotificationConfigurationData {
	d.ServerKey = serverKey
	return d
}

func (d *NotificationConfigurationData) SetGCMEndPoint(gcmEndPoint *string) *NotificationConfigurationData {
	d.GCMEndPoint = gcmEndPoint
	return d
}

func (d *NotificationConfigurationData) SetFCMEndPoint(fcmEndPoint *string) *NotificationConfigurationData {
	d.FCMEndPoint = fcmEndPoint
	return d
}

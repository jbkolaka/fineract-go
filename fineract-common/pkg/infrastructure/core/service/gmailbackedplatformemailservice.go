// Source: fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/GmailBackedPlatformEmailService.java
package service

// GmailBackedPlatformEmailService is a placeholder for the Java email service.
type GmailBackedPlatformEmailService struct {
	ExternalServicesReadPlatformService any
}

// NewGmailBackedPlatformEmailService creates a new service.
func NewGmailBackedPlatformEmailService(externalServices any) *GmailBackedPlatformEmailService {
	return &GmailBackedPlatformEmailService{ExternalServicesReadPlatformService: externalServices}
}
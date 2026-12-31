// Source: fineract/fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/PlatformEmailService.java
package service

// EmailDetail is a minimal data transfer object for emails.
type EmailDetail struct {
	Subject string
	Body    string
	Address string
	Contact string
}

// PlatformEmailService mirrors org.apache.fineract.infrastructure.core.service.PlatformEmailService.
type PlatformEmailService interface {

	SendToUserAccount(organisationName, contactName, address, username, unencodedPassword string)
	SendDefinedEmail(emailDetails EmailDetail)
	SendForgotPasswordEmail(organisationName, contactName, address, username, temporaryPassword string)
}
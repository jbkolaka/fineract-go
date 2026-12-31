package coredomain

// EmailDetail holds the details of an email.
type EmailDetail struct {
	Subject     string
	Body        string
	Address     string
	ContactName string
	HTML        bool
}

func NewEmailDetail(subject, body, address, contactName string) *EmailDetail {
	return NewEmailDetailWithHTML(subject, body, address, contactName, false)
}

func NewEmailDetailWithHTML(subject, body, address, contactName string, html bool) *EmailDetail {
	return &EmailDetail{
		Subject:     subject,
		Body:        body,
		Address:     address,
		ContactName: contactName,
		HTML:        html,
	}
}

func (e *EmailDetail) GetSubject() string {
	return e.Subject
}

func (e *EmailDetail) GetBody() string {
	return e.Body
}

func (e *EmailDetail) GetContactName() string {
	return e.ContactName
}

func (e *EmailDetail) GetAddress() string {
	return e.Address
}

func (e *EmailDetail) IsHTML() bool {
	return e.HTML
}

package data

// SMTPCredentialsData holds the SMTP credentials.
type SMTPCredentialsData struct {
	Username  string  `json:"username"`
	Password  string  `json:"password"`
	Host      string  `json:"host"`
	Port      string  `json:"port"`
	UseTLS    bool    `json:"useTLS"`
	FromEmail *string `json:"fromEmail"`
	FromName  *string `json:"fromName"`
}

func NewSMTPCredentialsData() *SMTPCredentialsData {
	return &SMTPCredentialsData{}
}

func (c *SMTPCredentialsData) SetPort(port string) *SMTPCredentialsData {
	c.Port = port
	return c
}

// FromEmail returns the from email, falling back to the username if not set.
func (c *SMTPCredentialsData) FromEmailValue() string {
	if c.FromEmail != nil {
		return *c.FromEmail
	}
	return c.Username
}

// FromName returns the from name, falling back to the username if not set.
func (c *SMTPCredentialsData) FromNameValue() string {
	if c.FromName != nil {
		return *c.FromName
	}
	return c.Username
}

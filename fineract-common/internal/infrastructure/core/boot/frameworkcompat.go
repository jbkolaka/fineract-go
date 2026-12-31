package boot

import (
	"net"
	"strconv"
)

type SSL struct{}
func (s *SSL) IsEnabled() bool { return false }

type ServerProperties struct{}
func (s *ServerProperties) SSL() *SSL { return &SSL{} }
func (s *ServerProperties) Address() net.IP { return nil }
func (s *ServerProperties) Servlet() struct{ ContextPath func() string } {
	return struct{ ContextPath func() string }{ContextPath: func() string { return "" }}
}
func (s *ServerProperties) Port() *int { return nil }

type WebEndpointProperties struct{}
func (w *WebEndpointProperties) BasePath() string { return "" }

type ManagementServerProperties struct{}
func (m *ManagementServerProperties) Port() *int { return nil }
func (m *ManagementServerProperties) SSL() *SSL { return &SSL{} }
func (m *ManagementServerProperties) Address() net.IP { return nil }
func (m *ManagementServerProperties) BasePath() string { return "" }

type WebServer interface {
	Port() *int
}
type WebServerApplicationContext interface {
	WebServer() WebServer
}

func itoa(v int) string { return strconv.Itoa(v) }

const FineractProfilesLiquibaseOnly = "liquibase-only"

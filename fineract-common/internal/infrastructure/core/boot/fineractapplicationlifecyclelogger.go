package boot

import (
	"log"
	"net"
	"strings"
)

// FineractApplicationLifecycleLogger logs the application lifecycle events.
//
// In Java this is a Spring @Component listening for ApplicationReadyEvent and
// ContextClosedEvent. Go has no Spring events; call OnApplicationReady during
// startup and OnApplicationClosing during graceful shutdown.
type FineractApplicationLifecycleLogger struct {
	applicationContext          interface{}
	serverProperties            *ServerProperties
	webEndpointProperties       *WebEndpointProperties
	managementServerProperties  *ManagementServerProperties
}

func NewFineractApplicationLifecycleLogger(
	applicationContext interface{},
	serverProperties *ServerProperties,
	webEndpointProperties *WebEndpointProperties,
	managementServerProperties *ManagementServerProperties,
) *FineractApplicationLifecycleLogger {
	return &FineractApplicationLifecycleLogger{
		applicationContext:         applicationContext,
		serverProperties:           serverProperties,
		webEndpointProperties:      webEndpointProperties,
		managementServerProperties: managementServerProperties,
	}
}

// OnApplicationReady logs the base URL and health URL when the application is
// ready.
func (l *FineractApplicationLifecycleLogger) OnApplicationReady() {
	serverPort := l.getServerPort()
	baseURL := l.createURL(l.serverProperties.SSL(), l.serverProperties.Address(), serverPort,
		l.serverProperties.Servlet().ContextPath())

	log.Printf(`info: Fineract lifecycle event:
========================================================================
    APACHE FINERACT IS READY
    Base URL: %s
    Health:   %s
========================================================================`, baseURL, l.createHealthURL(baseURL, serverPort))
}

// OnApplicationClosing logs the graceful shutdown event. Only the application's
// own context (not a child context that closes) is announced.
func (l *FineractApplicationLifecycleLogger) OnApplicationClosing(eventContext interface{}) {
	// Child contexts (for example the one behind a dedicated management port)
	// propagate their close event to the parent; only the application's own
	// context is worth announcing.
	if eventContext == l.applicationContext {
		log.Printf(`info: Fineract lifecycle event:
========================================================================
    APACHE FINERACT IS SHUTTING DOWN GRACEFULLY
========================================================================`)
	}
}

func (l *FineractApplicationLifecycleLogger) createHealthURL(baseURL string, serverPort *int) string {
	managementPort := l.managementServerProperties.Port()
	if managementPort == nil || (serverPort != nil && *managementPort == *serverPort) {
		return baseURL + l.webEndpointProperties.BasePath() + "/health"
	}

	// A dedicated management port is served by its own context: the server's
	// servlet context path does not apply and both the address and the SSL
	// settings fall back to the server's own when not overridden.
	ssl := l.managementServerProperties.SSL()
	if ssl == nil {
		ssl = l.serverProperties.SSL()
	}
	address := l.managementServerProperties.Address()
	if address == nil {
		address = l.serverProperties.Address()
	}
	return l.createURL(ssl, address, managementPort, l.managementServerProperties.BasePath()) +
		l.webEndpointProperties.BasePath() + "/health"
}

func (l *FineractApplicationLifecycleLogger) createURL(ssl *SSL, address net.IP, port *int, path string) string {
	scheme := "http"
	if ssl != nil && ssl.IsEnabled() {
		scheme = "https"
	}
	portPart := ""
	if port != nil {
		portPart = ":" + itoa(*port)
	}
	pathPart := ""
	if path != "" {
		pathPart = path
	}
	return scheme + "://" + formatHost(address) + portPart + pathPart
}

func formatHost(address net.IP) string {
	if address == nil {
		return "localhost"
	}
	host := address.String()
	if strings.Contains(host, ":") {
		return "[" + host + "]"
	}
	return host
}

func (l *FineractApplicationLifecycleLogger) getServerPort() *int {
	if webApplicationContext, ok := l.applicationContext.(WebServerApplicationContext); ok {
		if webApplicationContext.WebServer() != nil {
			return webApplicationContext.WebServer().Port()
		}
	}
	// Without an embedded web server (a WAR deployed into an external container)
	// the listen port belongs to the container, so the configured server.port is
	// only a best effort and can be missing altogether.
	return l.serverProperties.Port()
}

// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/IpAddressUtils.java
package service

import "net/http"

// IpAddressUtils mirrors IpAddressUtils.java.
type IpAddressUtils struct{}

// GetClientIp extracts the client IP from request attributes.
func (IpAddressUtils) GetClientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	return r.RemoteAddr
}
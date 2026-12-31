package config

import (
	"crypto/tls"
	"net/http"
	"time"
)

// OkHttp3Config configures the OkHttp client.
type OkHttp3Config struct {
	fineractProperties *FineractProperties
}

func NewOkHttp3Config(fineractProperties *FineractProperties) *OkHttp3Config {
	return &OkHttp3Config{fineractProperties: fineractProperties}
}

func (c *OkHttp3Config) OkHTTPClient() (*http.Client, error) {
	transport := &http.Transport{
		TLSHandshakeTimeout:   time.Duration(c.fineractProperties.ClientConnectTimeout) * time.Second,
		ResponseHeaderTimeout: time.Duration(c.fineractProperties.ClientReadTimeout) * time.Second,
	}

	if c.fineractProperties.InsecureHTTPClient != nil && *c.fineractProperties.InsecureHTTPClient {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	return &http.Client{Transport: transport}, nil
}

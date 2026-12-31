package batchcobsvc

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
)

// HTTPBatchDispatcher routes Batch API sub-requests to allowlisted downstream microservices.
// Only configured resource prefixes are allowed (prevents SSRF via arbitrary URLs).
type HTTPBatchDispatcher struct {
	Routes map[string]string
	Client *http.Client
}

func NewHTTPBatchDispatcher(routes map[string]string, client *http.Client) *HTTPBatchDispatcher {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	clean := make(map[string]string, len(routes))
	for k, v := range routes {
		if trimmed := strings.TrimRight(strings.TrimSpace(v), "/"); trimmed != "" {
			clean[strings.Trim(strings.TrimSpace(k), "/")] = trimmed
		}
	}
	return &HTTPBatchDispatcher{Routes: clean, Client: client}
}

func (d *HTTPBatchDispatcher) resolveURL(relativeURL string) (string, bool) {
	rel := strings.TrimLeft(strings.TrimSpace(relativeURL), "/")
	if rel == "" || strings.Contains(rel, "://") || strings.Contains(rel, "..") {
		return "", false
	}
	pathOnly := rel
	if i := strings.Index(pathOnly, "?"); i >= 0 {
		pathOnly = pathOnly[:i]
	}
	firstSeg := pathOnly
	if i := strings.Index(firstSeg, "/"); i >= 0 {
		firstSeg = firstSeg[:i]
	}
	base, ok := d.Routes[firstSeg]
	if !ok {
		return "", false
	}
	return base + "/v1/" + rel, true
}

func (d *HTTPBatchDispatcher) Dispatch(ctx context.Context, req BatchRequest) BatchResponse {
	targetURL, ok := d.resolveURL(req.RelativeURL)
	if !ok {
		return BatchResponse{
			RequestID:  req.RequestID,
			StatusCode: http.StatusBadRequest,
			Body:       `{"defaultUserMessage":"Batch relativeUrl is not allowlisted"}`,
		}
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = bytes.NewBufferString(req.Body)
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		return BatchResponse{RequestID: req.RequestID, StatusCode: http.StatusBadRequest, Body: `{"defaultUserMessage":"Invalid batch sub-request"}`}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set(httpkit.HeaderTenantID, core.TenantIDFromContext(ctx))
	for _, h := range req.Headers {
		if strings.EqualFold(h.Name, "Authorization") || strings.EqualFold(h.Name, "Content-Type") || strings.EqualFold(h.Name, httpkit.HeaderIdempotencyKey) {
			httpReq.Header.Set(h.Name, h.Value)
		}
	}
	resp, err := d.Client.Do(httpReq)
	if err != nil {
		return BatchResponse{RequestID: req.RequestID, StatusCode: http.StatusBadGateway, Body: `{"defaultUserMessage":"Downstream service unavailable"}`}
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	return BatchResponse{
		RequestID:  req.RequestID,
		StatusCode: resp.StatusCode,
		Body:       string(b),
	}
}

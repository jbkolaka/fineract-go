package core

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// BusinessDateType mirrors org.apache.fineract.infrastructure.businessdate.domain.BusinessDateType.
type BusinessDateType string

const (
	BusinessDateTypeBusiness BusinessDateType = "BUSINESS_DATE"
	BusinessDateTypeCOB      BusinessDateType = "COB_DATE"
)

func (t BusinessDateType) Valid() bool {
	return t == BusinessDateTypeBusiness || t == BusinessDateTypeCOB
}

// BusinessDateData mirrors org.apache.fineract.infrastructure.businessdate.data.BusinessDateData.
type BusinessDateData struct {
	Description string           `json:"description"`
	Type        BusinessDateType `json:"type"`
	Date        time.Time        `json:"date"`
}

// BusinessDateService abstracts reading/updating business and COB dates.
type BusinessDateService interface {
	GetBusinessDate(ctx context.Context, dateType BusinessDateType) (time.Time, error)
	SetBusinessDate(ctx context.Context, dateType BusinessDateType, date time.Time) error
}

type businessDateCtxKey struct{}

// WithBusinessDates attaches tenant business dates to ctx (replaces ThreadLocalDateContextUtil).
func WithBusinessDates(ctx context.Context, dates map[BusinessDateType]time.Time) context.Context {
	cp := make(map[BusinessDateType]time.Time, len(dates))
	for k, v := range dates {
		cp[k] = time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC)
	}
	return context.WithValue(ctx, businessDateCtxKey{}, cp)
}

// BusinessDateFromContext returns the date for dateType, falling back to today (UTC).
func BusinessDateFromContext(ctx context.Context, dateType BusinessDateType) time.Time {
	if m, ok := ctx.Value(businessDateCtxKey{}).(map[BusinessDateType]time.Time); ok {
		if d, exists := m[dateType]; exists {
			return d
		}
	}
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// InstanceMode mirrors Fineract read/write/batch instance mode flags.
type InstanceMode struct {
	ReadEnabled         bool `json:"readEnabled"`
	WriteEnabled        bool `json:"writeEnabled"`
	BatchWorkerEnabled  bool `json:"batchWorkerEnabled"`
	BatchManagerEnabled bool `json:"batchManagerEnabled"`
}

func DefaultInstanceMode() InstanceMode {
	return InstanceMode{
		ReadEnabled:         true,
		WriteEnabled:        true,
		BatchWorkerEnabled:  true,
		BatchManagerEnabled: true,
	}
}

func (m InstanceMode) RequireWrite() error {
	if !m.WriteEnabled {
		return &MethodNotAllowedException{Message: "Write operations are disabled on this instance."}
	}
	return nil
}

// Context metadata keys shared across microservices.
type (
	tenantCtxKey        struct{}
	requestIDCtxKey     struct{}
	correlationIDCtxKey struct{}
	idempotencyCtxKey   struct{}
)

func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantCtxKey{}, tenantID)
}
func TenantIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(tenantCtxKey{}).(string)
	if v == "" {
		return "default"
	}
	return v
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDCtxKey{}, id)
}
func RequestIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(requestIDCtxKey{}).(string)
	return v
}

func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, correlationIDCtxKey{}, id)
}
func CorrelationIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(correlationIDCtxKey{}).(string)
	return v
}

func WithIdempotencyKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, idempotencyCtxKey{}, key)
}
func IdempotencyKeyFromContext(ctx context.Context) string {
	v, _ := ctx.Value(idempotencyCtxKey{}).(string)
	return v
}

// CodeData mirrors org.apache.fineract.infrastructure.codes.data.CodeData.
type CodeData struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	SystemDefined bool   `json:"systemDefined"`
}

// CodeValueData mirrors org.apache.fineract.infrastructure.codes.data.CodeValueData.
type CodeValueData struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Position    int    `json:"position"`
	Active      bool   `json:"active"`
	Mandatory   bool   `json:"mandatory"`
}

// GlobalConfigurationProperty mirrors GlobalConfigurationPropertyData.
type GlobalConfigurationProperty struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	Value       *int64 `json:"value,omitempty"`
	StringValue string `json:"stringValue,omitempty"`
	Description string `json:"description,omitempty"`
	TrapDoor    bool   `json:"trapDoor"`
}

// EntityAccountType mirrors AccountNumberFormatConstants / EntityAccountType.
type EntityAccountType string

const (
	EntityAccountTypeClient  EntityAccountType = "CLIENT"
	EntityAccountTypeLoan    EntityAccountType = "LOAN"
	EntityAccountTypeSavings EntityAccountType = "SAVINGS"
	EntityAccountTypeCenter  EntityAccountType = "CENTER"
	EntityAccountTypeGroup   EntityAccountType = "GROUP"
	EntityAccountTypeShares  EntityAccountType = "SHARES"
)

// FormatAccountNumber produces a zero-padded 9-digit Fineract account number with optional prefix.
func FormatAccountNumber(id int64, prefix string) string {
	base := fmt.Sprintf("%09d", id)
	if prefix == "" {
		return base
	}
	return prefix + base
}

// CacheType mirrors org.apache.fineract.infrastructure.cache.domain.CacheType.
type CacheType int

const (
	CacheTypeNoCache    CacheType = 1
	CacheTypeSingleNode CacheType = 2
)

type cacheEntry[V any] struct {
	val       V
	expiresAt time.Time
}

// TTLCache is a concurrency-safe in-memory cache replacing Fineract's Ehcache single-node mode.
type TTLCache[K comparable, V any] struct {
	mu    sync.RWMutex
	ttl   time.Duration
	items map[K]cacheEntry[V]
}

func NewTTLCache[K comparable, V any](ttl time.Duration) *TTLCache[K, V] {
	return &TTLCache[K, V]{
		ttl:   ttl,
		items: make(map[K]cacheEntry[V]),
	}
}

func (c *TTLCache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	e, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		var zero V
		return zero, false
	}
	if c.ttl > 0 && time.Now().After(e.expiresAt) {
		c.Delete(key)
		var zero V
		return zero, false
	}
	return e.val, true
}

func (c *TTLCache[K, V]) Set(key K, val V) {
	c.mu.Lock()
	c.items[key] = cacheEntry[V]{val: val, expiresAt: time.Now().Add(c.ttl)}
	c.mu.Unlock()
}

func (c *TTLCache[K, V]) Delete(key K) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}

func (c *TTLCache[K, V]) Clear() {
	c.mu.Lock()
	clear(c.items)
	c.mu.Unlock()
}

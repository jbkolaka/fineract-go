package domain

import "strings"

// CacheType represents the type of cache.
type CacheType struct {
	value int
	code  string
}

var (
	CacheTypeInvalid    = CacheType{value: 0, code: "cacheType.invalid"}
	CacheTypeNoCache    = CacheType{value: 1, code: "cacheType.noCache"}
	CacheTypeSingleNode = CacheType{value: 2, code: "cacheType.singleNode"}
	CacheTypeMultiNode  = CacheType{value: 3, code: "cacheType.multiNode"}
)

var allCacheTypes = []CacheType{
	CacheTypeInvalid,
	CacheTypeNoCache,
	CacheTypeSingleNode,
	CacheTypeMultiNode,
}

func (t CacheType) Value() int {
	return t.value
}

func (t CacheType) Code() string {
	return t.code
}

func CacheTypeFromInt(value int) CacheType {
	for _, t := range allCacheTypes {
		if t.value == value {
			return t
		}
	}
	return CacheTypeInvalid
}

func (t CacheType) name() string {
	switch t {
	case CacheTypeInvalid:
		return "INVALID"
	case CacheTypeNoCache:
		return "NO_CACHE"
	case CacheTypeSingleNode:
		return "SINGLE_NODE"
	case CacheTypeMultiNode:
		return "MULTI_NODE"
	default:
		return ""
	}
}

// String returns the enum name with underscores replaced by spaces, matching
// the Java toString() override.
func (t CacheType) String() string {
	return strings.ReplaceAll(t.name(), "_", " ")
}

func (t CacheType) IsNoCache() bool {
	return t.value == CacheTypeNoCache.value
}

func (t CacheType) IsEhcache() bool {
	return t.value == CacheTypeSingleNode.value
}

func (t CacheType) IsDistributedCache() bool {
	return t.value == CacheTypeMultiNode.value
}

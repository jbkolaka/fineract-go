// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/HashingService.java
package service

import "hash/fnv"

// HashingService mirrors HashingService.java.
type HashingService struct{}

// ConsistentHash returns a bucket index for input across buckets.
func (HashingService) ConsistentHash(input int64, buckets int) int {
	if buckets <= 0 {
		return 0
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte{byte(input), byte(input >> 8), byte(input >> 16), byte(input >> 24), byte(input >> 32), byte(input >> 40), byte(input >> 48), byte(input >> 56)})
	return int(h.Sum64() % uint64(buckets))
}
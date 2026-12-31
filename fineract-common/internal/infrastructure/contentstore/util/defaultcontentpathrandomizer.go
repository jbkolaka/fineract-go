package util

import (
	"crypto/rand"
	"math/big"

	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// DefaultContentPathRandomizer randomizes a path segment with 16 alphabetic
// characters.
type DefaultContentPathRandomizer struct {
	properties *finconfig.FineractProperties
}

func NewDefaultContentPathRandomizer(properties *finconfig.FineractProperties) *DefaultContentPathRandomizer {
	return &DefaultContentPathRandomizer{properties: properties}
}

var _ ContentPathRandomizer = (*DefaultContentPathRandomizer)(nil)

// TODO: make length configurable
func (r *DefaultContentPathRandomizer) Randomize() string {
	return randomAlphabetic(16)
}

func randomAlphabetic(length int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	result := make([]byte, length)
	max := big.NewInt(int64(len(letters)))
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			// fall back to a fixed character on entropy failure
			result[i] = letters[0]
			continue
		}
		result[i] = letters[n.Int64()]
	}
	return string(result)
}

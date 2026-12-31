// Source: fineract-provider/src/main/java/org/apache/fineract/portfolio/account/service/AccountNumberGenerator.java
package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

const (
	defaultAccountNumberMaxLength = 9
	accountNoMaxLength            = 20

	accountNumberIDKey                   = "id"
	accountNumberEntityTypeKey           = "entityType"
	accountNumberClientTypeKey           = "clientType"
	accountNumberOfficeNameKey           = "officeName"
	accountNumberLoanProductShortNameKey = "loanProductShortName"
	accountNumberSavingsProductShortKey  = "savingsProductShortName"
	accountNumberShareProductShortKey    = "sharesProductShortName"
	accountNumberPrefixShortNameKey      = "prefixShortName"
)

// AccountNumberPrefixType enumerates supported account number prefixes.
type AccountNumberPrefixType int

const (
	AccountNumberPrefixClientType           AccountNumberPrefixType = 1
	AccountNumberPrefixOfficeName           AccountNumberPrefixType = 101
	AccountNumberPrefixLoanProductShortName AccountNumberPrefixType = 201
	AccountNumberPrefixSavingsProductShort  AccountNumberPrefixType = 301
	AccountNumberPrefixShortName            AccountNumberPrefixType = 401
)

// AccountNumberFormatConfig describes how an account number should be formatted.
type AccountNumberFormatConfig struct {
	PrefixType      *AccountNumberPrefixType
	PrefixCharacter string
}

// AccountNumberConflictChecker checks whether a generated account number already exists.
type AccountNumberConflictChecker interface {
	Exists(entityType, accountNumber string) (bool, error)
}

// AccountNumberGenerator mirrors org.apache.fineract.portfolio.account.service.AccountNumberGenerator.
type AccountNumberGenerator struct {
	CustomLengthEnabled bool
	CustomLength        int
	RandomEnabled       bool
	ConflictChecker     AccountNumberConflictChecker
}

// NewAccountNumberGenerator creates a new AccountNumberGenerator.
func NewAccountNumberGenerator() *AccountNumberGenerator {
	return &AccountNumberGenerator{CustomLength: defaultAccountNumberMaxLength}
}

// GenerateFromProperties formats an account number from entity properties and optional format config.
func (g *AccountNumberGenerator) GenerateFromProperties(props map[string]string, format *AccountNumberFormatConfig) (string, error) {
	maxLen := defaultAccountNumberMaxLength
	if g != nil && g.CustomLengthEnabled && g.CustomLength > 0 {
		maxLen = g.CustomLength
	}
	id := props[accountNumberIDKey]
	accountNumber := leftPadZero(id, maxLen)

	if g != nil && g.RandomEnabled {
		rnd, err := randomDigits(maxLen)
		if err != nil {
			return "", err
		}
		accountNumber = rnd
	}
	accountNumber = leftPadZero(accountNumber, maxLen)

	if format != nil && format.PrefixType != nil {
		var prefix string
		switch *format.PrefixType {
		case AccountNumberPrefixClientType:
			prefix = props[accountNumberClientTypeKey]
		case AccountNumberPrefixOfficeName:
			prefix = props[accountNumberOfficeNameKey]
		case AccountNumberPrefixLoanProductShortName:
			prefix = props[accountNumberLoanProductShortNameKey]
		case AccountNumberPrefixSavingsProductShort:
			prefix = props[accountNumberSavingsProductShortKey]
		case AccountNumberPrefixShortName:
			prefix = generatePrefix(id, maxLen, format.PrefixCharacter)
		}
		if len(prefix) > 10 {
			prefix = prefix[:10]
		}
		if *format.PrefixType == AccountNumberPrefixShortName {
			prefixLen := len(prefix)
			if g != nil && g.RandomEnabled {
				if prefixLen < len(accountNumber) {
					accountNumber = accountNumber[prefixLen:]
				} else {
					accountNumber = ""
				}
			} else {
				accountNumber = leftPadZero(id, max(0, maxLen-prefixLen))
			}
		} else {
			if len(id) > len(accountNumber) {
				accountNumber = leftPadZero(accountNumber, len(id))
			}
			prefixRoom := max(0, accountNoMaxLength-len(accountNumber))
			if len(prefix) > prefixRoom {
				prefix = prefix[:prefixRoom]
			}
		}
		accountNumber = prefix + accountNumber
	}

	if g != nil && g.RandomEnabled && g.ConflictChecker != nil {
		if entityType := props[accountNumberEntityTypeKey]; entityType != "" {
			conflict, err := g.ConflictChecker.Exists(entityType, accountNumber)
			if err != nil {
				return "", err
			}
			if conflict {
				return g.GenerateFromProperties(props, format)
			}
		}
	}
	return accountNumber, nil
}

// GenerateClient generates a client account number.
func (g *AccountNumberGenerator) GenerateClient(id int64, officeName, clientType string, format *AccountNumberFormatConfig) (string, error) {
	props := map[string]string{
		accountNumberIDKey:         fmt.Sprintf("%d", id),
		accountNumberOfficeNameKey: officeName,
		accountNumberEntityTypeKey: "client",
	}
	if clientType != "" {
		props[accountNumberClientTypeKey] = clientType
	}
	return g.GenerateFromProperties(props, format)
}

// GenerateLoan generates a loan account number.
func (g *AccountNumberGenerator) GenerateLoan(id int64, officeName, productShortName string, format *AccountNumberFormatConfig) (string, error) {
	return g.GenerateFromProperties(map[string]string{
		accountNumberIDKey:                   fmt.Sprintf("%d", id),
		accountNumberOfficeNameKey:           officeName,
		accountNumberLoanProductShortNameKey: productShortName,
		accountNumberEntityTypeKey:           "loan",
	}, format)
}

// GenerateSavings generates a savings account number.
func (g *AccountNumberGenerator) GenerateSavings(id int64, officeName, productShortName string, format *AccountNumberFormatConfig) (string, error) {
	return g.GenerateFromProperties(map[string]string{
		accountNumberIDKey:                  fmt.Sprintf("%d", id),
		accountNumberOfficeNameKey:          officeName,
		accountNumberSavingsProductShortKey: productShortName,
		accountNumberEntityTypeKey:          "savingsAccount",
	}, format)
}

// GenerateShares generates a share account number.
func (g *AccountNumberGenerator) GenerateShares(id int64, productShortName string, format *AccountNumberFormatConfig) (string, error) {
	return g.GenerateFromProperties(map[string]string{
		accountNumberIDKey:                fmt.Sprintf("%d", id),
		accountNumberShareProductShortKey: productShortName,
		accountNumberEntityTypeKey:        "shareAccount",
	}, format)
}

// GenerateGroup generates a group account number.
func (g *AccountNumberGenerator) GenerateGroup(id int64, officeName string, format *AccountNumberFormatConfig) (string, error) {
	return g.GenerateFromProperties(map[string]string{
		accountNumberIDKey:         fmt.Sprintf("%d", id),
		accountNumberOfficeNameKey: officeName,
		accountNumberEntityTypeKey: "group",
	}, format)
}

// GenerateCenter generates a center account number.
func (g *AccountNumberGenerator) GenerateCenter(id int64, officeName string, format *AccountNumberFormatConfig) (string, error) {
	return g.GenerateFromProperties(map[string]string{
		accountNumberIDKey:         fmt.Sprintf("%d", id),
		accountNumberOfficeNameKey: officeName,
		accountNumberEntityTypeKey: "center",
	}, format)
}

func generatePrefix(id string, maxLen int, prefix string) string {
	excess := len(prefix) + len(id) - maxLen
	if excess > 0 && excess < len(prefix) {
		return prefix[:len(prefix)-excess]
	}
	if excess >= len(prefix) {
		return ""
	}
	return prefix
}

func leftPadZero(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return strings.Repeat("0", width-len(s)) + s
}

func randomDigits(length int) (string, error) {
	if length <= 0 {
		return "", nil
	}
	for {
		var b strings.Builder
		b.Grow(length)
		for range length {
			n, err := rand.Int(rand.Reader, big.NewInt(10))
			if err != nil {
				return "", err
			}
			b.WriteByte(byte('0' + n.Int64()))
		}
		out := b.String()
		if strings.TrimLeft(out, "0") != "" {
			return out, nil
		}
	}
}

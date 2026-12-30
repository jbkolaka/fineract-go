package core

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// RoundingMode mirrors java.math.RoundingMode for exact monetary calculations.
type RoundingMode int

const (
	RoundingHalfEven RoundingMode = iota
	RoundingHalfUp
	RoundingDown
	RoundingUp
	RoundingCeiling
	RoundingFloor
)

// Decimal is an immutable exact arbitrary-precision decimal backed by *big.Rat.
// Never use float64 for financial amounts, balances, interest, or fees.
type Decimal struct {
	r *big.Rat
}

// ZeroDecimal returns exact 0.
func ZeroDecimal() Decimal {
	return Decimal{r: new(big.Rat)}
}

// ParseDecimal parses an exact decimal string (no float rounding).
func ParseDecimal(s string) (Decimal, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Decimal{}, errors.New("decimal string is empty")
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return Decimal{}, fmt.Errorf("invalid decimal: %q", s)
	}
	return Decimal{r: r}, nil
}

// MustParseDecimal panics if s is not a valid decimal literal.
func MustParseDecimal(s string) Decimal {
	d, err := ParseDecimal(s)
	if err != nil {
		panic(err)
	}
	return d
}

// DecimalFromInt64 returns an exact Decimal from an int64.
func DecimalFromInt64(v int64) Decimal {
	return Decimal{r: big.NewRat(v, 1)}
}

func (d Decimal) rat() *big.Rat {
	if d.r == nil {
		return new(big.Rat)
	}
	return d.r
}

func (d Decimal) Add(o Decimal) Decimal {
	return Decimal{r: new(big.Rat).Add(d.rat(), o.rat())}
}

func (d Decimal) Sub(o Decimal) Decimal {
	return Decimal{r: new(big.Rat).Sub(d.rat(), o.rat())}
}

func (d Decimal) Mul(o Decimal) Decimal {
	return Decimal{r: new(big.Rat).Mul(d.rat(), o.rat())}
}

func (d Decimal) Div(o Decimal) (Decimal, error) {
	if o.IsZero() {
		return Decimal{}, errors.New("division by zero")
	}
	return Decimal{r: new(big.Rat).Quo(d.rat(), o.rat())}, nil
}

func (d Decimal) Neg() Decimal {
	return Decimal{r: new(big.Rat).Neg(d.rat())}
}

func (d Decimal) Abs() Decimal {
	return Decimal{r: new(big.Rat).Abs(d.rat())}
}

func (d Decimal) Cmp(o Decimal) int { return d.rat().Cmp(o.rat()) }
func (d Decimal) IsZero() bool      { return d.rat().Sign() == 0 }
func (d Decimal) IsPositive() bool  { return d.rat().Sign() > 0 }
func (d Decimal) IsNegative() bool  { return d.rat().Sign() < 0 }
func (d Decimal) Equal(o Decimal) bool {
	return d.rat().Cmp(o.rat()) == 0
}

// Round scales d to the given number of decimal places using mode.
func (d Decimal) Round(scale int, mode RoundingMode) Decimal {
	if scale < 0 {
		scale = 0
	}
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	scaled := new(big.Rat).Mul(d.rat(), new(big.Rat).SetInt(factor))
	num := new(big.Int).Set(scaled.Num())
	den := new(big.Int).Set(scaled.Denom())
	neg := num.Sign() < 0
	if neg {
		num.Neg(num)
	}
	quo, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() > 0 {
		twiceRem := new(big.Int).Lsh(rem, 1)
		cmpHalf := twiceRem.Cmp(den)
		inc := false
		switch mode {
		case RoundingDown:
			inc = false
		case RoundingUp:
			inc = true
		case RoundingCeiling:
			inc = !neg
		case RoundingFloor:
			inc = neg
		case RoundingHalfUp:
			inc = cmpHalf >= 0
		case RoundingHalfEven:
			if cmpHalf > 0 {
				inc = true
			} else if cmpHalf == 0 {
				inc = quo.Bit(0) == 1
			}
		}
		if inc {
			quo.Add(quo, big.NewInt(1))
		}
	}
	if neg {
		quo.Neg(quo)
	}
	return Decimal{r: new(big.Rat).SetFrac(quo, factor)}
}

// StringFixed formats d rounded with HALF_EVEN to exactly scale fractional digits.
func (d Decimal) StringFixed(scale int) string {
	return d.Round(scale, RoundingHalfEven).rat().FloatString(scale)
}

// MonetaryCurrency mirrors org.apache.fineract.organisation.monetary.domain.MonetaryCurrency.
type MonetaryCurrency struct {
	Code             string `json:"code"`
	DigitsAfterDec   int    `json:"decimalPlaces"`
	InMultiplesOf    int    `json:"inMultiplesOf,omitempty"`
}

// Money mirrors org.apache.fineract.organisation.monetary.domain.Money.
type Money struct {
	Currency MonetaryCurrency
	Amount   Decimal
}

func NewMoney(currency MonetaryCurrency, amount Decimal) Money {
	return Money{
		Currency: currency,
		Amount:   amount.Round(currency.DigitsAfterDec, RoundingHalfEven),
	}
}

func ZeroMoney(currency MonetaryCurrency) Money {
	return Money{Currency: currency, Amount: ZeroDecimal()}
}

func (m Money) ensureSameCurrency(o Money) error {
	if m.Currency.Code != o.Currency.Code {
		return fmt.Errorf("currency mismatch: %s vs %s", m.Currency.Code, o.Currency.Code)
	}
	return nil
}

func (m Money) Plus(o Money) (Money, error) {
	if err := m.ensureSameCurrency(o); err != nil {
		return Money{}, err
	}
	return NewMoney(m.Currency, m.Amount.Add(o.Amount)), nil
}

func (m Money) Minus(o Money) (Money, error) {
	if err := m.ensureSameCurrency(o); err != nil {
		return Money{}, err
	}
	return NewMoney(m.Currency, m.Amount.Sub(o.Amount)), nil
}

func (m Money) String() string {
	return m.Currency.Code + " " + m.Amount.StringFixed(m.Currency.DigitsAfterDec)
}

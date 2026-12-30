package constraints

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type DateFormatValidator struct{}

type datePatternToken struct {
	literal string
	symbol  rune
	count   int
}

func (DateFormatValidator) IsValid(value *string) bool {
	return value == nil || strings.TrimSpace(*value) == "" || IsValidDateTimePattern(*value)
}

func IsValidDateTimePattern(pattern string) bool {
	_, err := tokenizeDatePattern(pattern)
	return err == nil
}

func tokenizeDatePattern(pattern string) ([]datePatternToken, error) {
	if strings.TrimSpace(pattern) == "" {
		return nil, nil
	}

	var tokens []datePatternToken
	var literal strings.Builder
	quoted := false
	optionalDepth := 0
	for i := 0; i < len(pattern); {
		char, charSize := utf8.DecodeRuneInString(pattern[i:])
		if char == '\'' {
			if i+1 < len(pattern) && pattern[i+1] == '\'' {
				literal.WriteByte('\'')
				i += 2
				continue
			}
			quoted = !quoted
			i++
			continue
		}
		if quoted {
			literal.WriteRune(char)
			i += charSize
			continue
		}
		if char == '[' || char == ']' {
			flushLiteral(&tokens, &literal)
			if char == '[' {
				optionalDepth++
			} else {
				optionalDepth--
				if optionalDepth < 0 {
					return nil, fmt.Errorf("unmatched closing optional section")
				}
			}
			i += charSize
			continue
		}
		if unicode.IsLetter(char) {
			flushLiteral(&tokens, &literal)
			end := i
			count := 0
			for end < len(pattern) {
				next, size := utf8.DecodeRuneInString(pattern[end:])
				if next != char {
					break
				}
				count++
				end += size
			}
			if !isDatePatternLetter(char) {
				return nil, fmt.Errorf("unsupported date pattern letter %q", char)
			}
			if err := validatePatternWidth(char, count); err != nil {
				return nil, err
			}
			tokens = append(tokens, datePatternToken{symbol: char, count: count})
			i = end
			continue
		}
		if strings.ContainsRune("#{}", char) {
			return nil, fmt.Errorf("reserved date pattern character %q must be quoted", char)
		}
		literal.WriteRune(char)
		i += charSize
	}
	if quoted {
		return nil, fmt.Errorf("unterminated quoted literal")
	}
	if optionalDepth != 0 {
		return nil, fmt.Errorf("unterminated optional section")
	}
	flushLiteral(&tokens, &literal)
	return tokens, nil
}

func isDatePatternLetter(char rune) bool {
	return strings.ContainsRune("GyYuQqMLwWdDFEecaBhHKkmsSAnNVzvOXxZpB", char)
}

func validatePatternWidth(symbol rune, width int) error {
	switch symbol {
	case 'V':
		if width != 2 {
			return fmt.Errorf("date pattern letter V must occur exactly twice")
		}
	case 'O':
		if width != 1 && width != 4 {
			return fmt.Errorf("date pattern letter O must occur once or four times")
		}
	case 'X', 'x':
		if width > 5 {
			return fmt.Errorf("date pattern letter %c cannot occur more than five times", symbol)
		}
	case 'Z':
		if width > 5 {
			return fmt.Errorf("date pattern letter Z cannot occur more than five times")
		}
	case 'F', 'W':
		if width != 1 {
			return fmt.Errorf("date pattern letter %c must occur once", symbol)
		}
	case 'd', 'H', 'h', 'K', 'k', 'm', 's':
		if width > 2 {
			return fmt.Errorf("date pattern letter %c cannot occur more than twice", symbol)
		}
	case 'M', 'L':
		if width > 5 {
			return fmt.Errorf("date pattern letter %c cannot occur more than five times", symbol)
		}
	case 'S':
		if width > 9 {
			return fmt.Errorf("fractional seconds cannot have more than nine digits")
		}
	}
	return nil
}

func flushLiteral(tokens *[]datePatternToken, literal *strings.Builder) {
	if literal.Len() == 0 {
		return
	}
	*tokens = append(*tokens, datePatternToken{literal: literal.String()})
	literal.Reset()
}

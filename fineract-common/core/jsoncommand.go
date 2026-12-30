package core

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// JsonCommand mirrors org.apache.fineract.infrastructure.core.api.JsonCommand together with
// the extraction helpers of FromJsonHelper and JsonParserHelper.
type JsonCommand struct {
	JSON  string
	Value map[string]any
}

func NewJsonCommand(raw string) (*JsonCommand, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, &InvalidJsonException{}
	}
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, &InvalidJsonException{}
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, &InvalidJsonException{}
	}
	return &JsonCommand{JSON: raw, Value: m}, nil
}

func (c *JsonCommand) HasParameter(name string) bool {
	_, ok := c.Value[name]
	return ok
}

func (c *JsonCommand) ParameterExists(name string) bool {
	return c.HasParameter(name)
}

// CheckForUnsupportedParameters mirrors FromJsonHelper.checkForUnsupportedParameters.
func (c *JsonCommand) CheckForUnsupportedParameters(supported map[string]bool) error {
	var unsupported []string
	for k := range c.Value {
		if !supported[k] {
			unsupported = append(unsupported, k)
		}
	}
	if len(unsupported) > 0 {
		sort.Strings(unsupported)
		return &UnsupportedParameterException{UnsupportedParameters: unsupported}
	}
	return nil
}

func (c *JsonCommand) ExtractString(name string) string {
	v, ok := c.Value[name]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

func (c *JsonCommand) StringValueOfParameterNamed(name string) string {
	return c.ExtractString(name)
}

func (c *JsonCommand) ExtractLong(name string) *int64 {
	v, ok := c.Value[name]
	if !ok || v == nil {
		return nil
	}
	switch x := v.(type) {
	case float64:
		n := int64(x)
		return &n
	case json.Number:
		n, err := x.Int64()
		if err == nil {
			return &n
		}
	case string:
		if strings.TrimSpace(x) != "" {
			n, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
			if err == nil {
				return &n
			}
		}
	case bool:
		// Gson's JsonPrimitive.getAsString() on a boolean yields "true"/"false",
		// which Long.valueOf rejects; mirror that by returning nil.
		return nil
	}
	return nil
}

func (c *JsonCommand) LongValueOfParameterNamed(name string) *int64 {
	return c.ExtractLong(name)
}

func (c *JsonCommand) ExtractIntegerSansLocale(name string) *int {
	n := c.ExtractLong(name)
	if n == nil {
		return nil
	}
	i := int(*n)
	return &i
}

func (c *JsonCommand) IntegerValueSansLocaleOfParameterNamed(name string) *int {
	return c.ExtractIntegerSansLocale(name)
}

func (c *JsonCommand) ExtractBoolean(name string) *bool {
	v, ok := c.Value[name]
	if !ok || v == nil {
		return nil
	}
	switch x := v.(type) {
	case bool:
		return &x
	case string:
		if strings.TrimSpace(x) != "" {
			b, err := strconv.ParseBool(strings.TrimSpace(x))
			if err == nil {
				return &b
			}
		}
	}
	return nil
}

func (c *JsonCommand) BooleanObjectValueOfParameterNamed(name string) *bool {
	return c.ExtractBoolean(name)
}

func (c *JsonCommand) BooleanPrimitiveValueOfParameterNamed(name string) bool {
	b := c.ExtractBoolean(name)
	return b != nil && *b
}

func (c *JsonCommand) DateFormat() string {
	return c.ExtractString("dateFormat")
}

func (c *JsonCommand) Locale() string {
	return c.ExtractString("locale")
}

func (c *JsonCommand) ExtractLocale() string {
	return c.ExtractString("locale")
}

// LocalDate parses a date parameter following JsonParserHelper.extractLocalDateNamed:
// dateFormat and locale are mandatory when a date value is present.
func (c *JsonCommand) LocalDate(name string) (*time.Time, error) {
	if !c.HasParameter(name) {
		return nil, nil
	}
	raw := c.ExtractString(name)
	if raw == "" {
		return nil, nil
	}
	dateFormat := c.ExtractString("dateFormat")
	locale := c.ExtractString("locale")
	return ParseFineractDate(raw, name, dateFormat, locale)
}

func (c *JsonCommand) LocalTimeValueOfParameterNamed(name string) (*time.Time, error) {
	return c.LocalDate(name)
}

func (c *JsonCommand) IsChangeInStringParameterNamed(name string, existing string) bool {
	return c.HasParameter(name) && c.StringValueOfParameterNamed(name) != existing
}

func (c *JsonCommand) IsChangeInLongParameterNamed(name string, existing *int64) bool {
	if !c.HasParameter(name) {
		return false
	}
	v := c.ExtractLong(name)
	if v == nil && existing == nil {
		return false
	}
	if v == nil || existing == nil {
		return true
	}
	return *v != *existing
}

func (c *JsonCommand) IsChangeInIntegerParameterNamed(name string, existing *int) bool {
	if !c.HasParameter(name) {
		return false
	}
	v := c.ExtractIntegerSansLocale(name)
	if v == nil && existing == nil {
		return false
	}
	if v == nil || existing == nil {
		return true
	}
	return *v != *existing
}

func (c *JsonCommand) IsChangeInLocalDateParameterNamed(name string, existing *time.Time) bool {
	if !c.HasParameter(name) {
		return false
	}
	v, err := c.LocalDate(name)
	if err != nil {
		return false
	}
	return !SameDate(v, existing)
}

// SameDate mirrors DateUtils.isDifferentDateByComparingLocalDate portion of differenceExists.
func SameDate(a, b *time.Time) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

// Date returns a UTC midnight time.Time equivalent to java.time.LocalDate.
func Date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// IsAfter mirrors DateUtils.isAfter(LocalDate, LocalDate).
func IsAfter(a, b *time.Time) bool {
	if a == nil || b == nil {
		return false
	}
	return a.After(*b)
}

// IsBefore mirrors DateUtils.isBefore(LocalDate, LocalDate).
func IsBefore(a, b *time.Time) bool {
	if a == nil || b == nil {
		return false
	}
	return a.Before(*b)
}

// IsDateInTheFuture mirrors DateUtils.isDateInTheFuture using businessLocalDate.
func IsDateInTheFuture(d, today *time.Time) bool {
	return IsAfter(d, today)
}

var javaMonthNames = map[string]map[string]time.Month{
	"en": {
		"january": 1, "february": 2, "march": 3, "april": 4, "may": 5, "june": 6,
		"july": 7, "august": 8, "september": 9, "october": 10, "november": 11, "december": 12,
		"jan": 1, "feb": 2, "mar": 3, "apr": 4, "jun": 6, "jul": 7, "aug": 8,
		"sep": 9, "sept": 9, "oct": 10, "nov": 11, "dec": 12,
	},
	"fr": {
		"janvier": 1, "février": 2, "fevrier": 2, "mars": 3, "avril": 4, "mai": 5, "juin": 6,
		"juillet": 7, "août": 8, "aout": 8, "septembre": 9, "octobre": 10, "novembre": 11, "décembre": 12, "decembre": 12,
		"janv": 1, "févr": 2, "fevr": 2, "avr": 4, "juil": 7, "sept": 9, "oct": 10, "nov": 11, "déc": 12, "dec": 12,
	},
	"es": {
		"enero": 1, "febrero": 2, "marzo": 3, "abril": 4, "mayo": 5, "junio": 6,
		"julio": 7, "agosto": 8, "septiembre": 9, "octubre": 10, "noviembre": 11, "diciembre": 12,
		"ene": 1, "feb": 2, "mar": 3, "abr": 4, "may": 5, "jun": 6, "jul": 7, "ago": 8,
		"sep": 9, "oct": 10, "nov": 11, "dic": 12,
	},
	"de": {
		"januar": 1, "februar": 2, "märz": 3, "maerz": 3, "april": 4, "mai": 5, "juni": 6,
		"juli": 7, "august": 8, "september": 9, "oktober": 10, "november": 11, "dezember": 12,
		"jan": 1, "feb": 2, "mär": 3, "maer": 3, "apr": 4, "jun": 6, "jul": 7, "aug": 8,
		"sep": 9, "okt": 10, "nov": 11, "dez": 12,
	},
	"pt": {
		"janeiro": 1, "fevereiro": 2, "março": 3, "marco": 3, "abril": 4, "maio": 5, "junho": 6,
		"julho": 7, "agosto": 8, "setembro": 9, "outubro": 10, "novembro": 11, "dezembro": 12,
		"jan": 1, "fev": 2, "mar": 3, "abr": 4, "mai": 5, "jun": 6, "jul": 7, "ago": 8,
		"set": 9, "out": 10, "nov": 11, "dez": 12,
	},
}

// ParseFineractDate mirrors JsonParserHelper.convertDateTimeFrom for the Java date/time
// patterns accepted by Fineract (y, M, L, d, H, h, m, s, a, E).
func ParseFineractDate(value, parameterName, dateFormat, localeStr string) (*time.Time, error) {
	locale := strings.ToLower(strings.SplitN(strings.TrimSpace(localeStr), "_", 2)[0])
	missing := []ApiParameterError{}
	if strings.TrimSpace(dateFormat) == "" {
		missing = append(missing, ParameterError("validation.msg.missing.dateFormat.parameter",
			fmt.Sprintf("The parameter `%s` requires a `dateFormat` parameter to be passed with it.", parameterName), parameterName))
	}
	if locale == "" {
		missing = append(missing, ParameterError("validation.msg.missing.locale.parameter",
			fmt.Sprintf("The parameter `%s` requires a `locale` parameter to be passed with it.", parameterName), parameterName))
	}
	if len(missing) > 0 {
		return nil, &PlatformApiDataValidationException{Errors: missing}
	}

	parsed, err := parseJavaPattern(value, dateFormat, locale)
	if err != nil {
		msg := fmt.Sprintf("The parameter `%s` is invalid based on the dateFormat: `%s` and locale: `%s` provided:",
			parameterName, dateFormat, localeStr)
		return nil, &PlatformApiDataValidationException{Errors: []ApiParameterError{
			ParameterError("validation.msg.invalid.dateFormat.format", msg, parameterName, value, dateFormat),
		}}
	}
	return parsed, nil
}

func javaPatternTokens(pattern string) ([]string, bool) {
	var tokens []string
	inQuote := false
	for i := 0; i < len(pattern); {
		c := pattern[i]
		if c == '\'' {
			if i+1 < len(pattern) && pattern[i+1] == '\'' {
				tokens = append(tokens, "'")
				i += 2
				continue
			}
			inQuote = !inQuote
			i++
			continue
		}
		if inQuote {
			tokens = append(tokens, pattern[i:i+1])
			i++
			continue
		}
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			j := i + 1
			for j < len(pattern) && pattern[j] == c {
				j++
			}
			n := j - i
			if c == 'y' || c == 'Y' || c == 'u' || c == 'M' || c == 'L' || c == 'd' || c == 'D' ||
				c == 'h' || c == 'H' || c == 'K' || c == 'k' || c == 'm' || c == 's' || c == 'S' || c == 'a' || c == 'E' {
				tokens = append(tokens, strings.Repeat(string(c), n))
			} else {
				return nil, false
			}
			i = j
			continue
		}
		tokens = append(tokens, pattern[i:i+1])
		i++
	}
	return tokens, !inQuote
}

func parseJavaPattern(value, pattern, locale string) (*time.Time, error) {
	tokens, ok := javaPatternTokens(pattern)
	if !ok {
		return nil, fmt.Errorf("invalid pattern")
	}
	monthNames := javaMonthNames[locale]
	if monthNames == nil {
		monthNames = javaMonthNames["en"]
	}

	fields := map[string]int{}
	pos := 0
	matchLiteral := func(lit string) error {
		if len(value)-pos < len(lit) || !strings.EqualFold(value[pos:pos+len(lit)], lit) {
			return fmt.Errorf("literal mismatch")
		}
		pos += len(lit)
		return nil
	}
	readDigits := func(max int) (int, error) {
		start := pos
		for pos < len(value) && pos-start < max && value[pos] >= '0' && value[pos] <= '9' {
			pos++
		}
		if pos == start {
			return 0, fmt.Errorf("expected digits")
		}
		return strconv.Atoi(value[start:pos])
	}
	readText := func(month bool) (int, error) {
		start := pos
		for pos < len(value) && ((value[pos] >= 'a' && value[pos] <= 'z') || (value[pos] >= 'A' && value[pos] <= 'Z')) {
			pos++
		}
		if pos == start {
			return 0, fmt.Errorf("expected text")
		}
		word := strings.ToLower(value[start:pos])
		if month {
			if m, found := monthNames[word]; found {
				return int(m), nil
			}
			for full, m := range monthNames {
				if len(full) >= 3 && strings.HasPrefix(full, word) {
					return int(m), nil
				}
			}
			return 0, fmt.Errorf("unknown month")
		}
		return 0, nil
	}

	// Optional " HH:mm:ss" suffix appended by JsonParserHelper.convertDateTimeFrom.
	main := tokens
	if len(tokens) > 0 && tokens[len(tokens)-1] == " " {
		main = tokens[:len(tokens)-1]
	}

	for i := 0; i < len(main); i++ {
		tok := main[i]
		switch tok[0] {
		case 'y', 'Y', 'u':
			n, err := readDigits(10)
			if err != nil {
				return nil, err
			}
			if len(tok) == 2 && n < 100 {
				if n >= 70 {
					n += 1900
				} else {
					n += 2000
				}
			}
			fields["year"] = n
		case 'M', 'L':
			if len(tok) >= 3 {
				m, err := readText(true)
				if err != nil {
					return nil, err
				}
				fields["month"] = m
			} else {
				m, err := readDigits(2)
				if err != nil {
					return nil, err
				}
				fields["month"] = m
			}
		case 'd':
			n, err := readDigits(2)
			if err != nil {
				return nil, err
			}
			fields["day"] = n
		case 'H', 'k':
			n, err := readDigits(2)
			if err != nil {
				return nil, err
			}
			fields["hour"] = n
		case 'h', 'K':
			n, err := readDigits(2)
			if err != nil {
				return nil, err
			}
			fields["hour12"] = n
		case 'm':
			n, err := readDigits(2)
			if err != nil {
				return nil, err
			}
			fields["minute"] = n
		case 's':
			n, err := readDigits(2)
			if err != nil {
				return nil, err
			}
			fields["second"] = n
		case 'a':
			start := pos
			for pos < len(value) && pos-start < 2 && ((value[pos] >= 'a' && value[pos] <= 'z') || (value[pos] >= 'A' && value[pos] <= 'Z')) {
				pos++
			}
			ampm := strings.ToLower(value[start:pos])
			switch ampm {
			case "am":
				fields["am"] = 1
			case "pm":
				fields["am"] = 0
			default:
				return nil, fmt.Errorf("invalid am/pm")
			}
		case 'E':
			if _, err := readText(false); err != nil {
				return nil, err
			}
		default:
			if err := matchLiteral(tok); err != nil {
				return nil, err
			}
		}
	}

	if len(tokens) > len(main) && strings.TrimSpace(tokens[len(main)]) == "" {
		rest := strings.TrimSpace(value[pos:])
		if rest != "" {
			timeParts := strings.Split(rest, ":")
			if len(timeParts) < 2 || len(timeParts) > 3 {
				return nil, fmt.Errorf("invalid time suffix")
			}
			h, err := strconv.Atoi(timeParts[0])
			if err != nil {
				return nil, err
			}
			min, err := strconv.Atoi(timeParts[1])
			if err != nil {
				return nil, err
			}
			sec := 0
			if len(timeParts) == 3 {
				sec, err = strconv.Atoi(timeParts[2])
				if err != nil {
					return nil, err
				}
			}
			fields["hour"], fields["minute"], fields["second"] = h, min, sec
		}
	} else if strings.TrimSpace(value[pos:]) != "" {
		return nil, fmt.Errorf("unexpected trailing input")
	}

	year, hasYear := fields["year"]
	month, hasMonth := fields["month"]
	day, hasDay := fields["day"]
	if !hasYear || !hasMonth || !hasDay {
		return nil, fmt.Errorf("missing date fields")
	}
	if month < 1 || month > 12 || year < 1 || year > 9999 {
		return nil, fmt.Errorf("date out of range")
	}
	maxDay := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day < 1 || day > maxDay {
		return nil, fmt.Errorf("invalid day of month")
	}
	hour := fields["hour"]
	if h12, ok := fields["hour12"]; ok {
		if h12 < 1 || h12 > 12 {
			return nil, fmt.Errorf("invalid 12-hour value")
		}
		hour = h12 % 12
		if am, ok := fields["am"]; ok && am == 0 {
			hour += 12
		}
	}
	if hour < 0 || hour > 23 || fields["minute"] > 59 || fields["second"] > 59 {
		return nil, fmt.Errorf("invalid time")
	}
	t := Date(year, time.Month(month), day).Add(time.Duration(hour)*time.Hour +
		time.Duration(fields["minute"])*time.Minute + time.Duration(fields["second"])*time.Second)
	return &t, nil
}

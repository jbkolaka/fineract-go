// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/FrequencyTypeUtil.java
package service

// FrequencyTypeUtil provides frequency comparison helpers.
type FrequencyTypeUtil struct{}

func FrequencyToDays(frequency int, frequencyType string) int {
	switch frequencyType {
	case "DAYS":
		return frequency
	case "WEEKS":
		return frequency * 7
	case "MONTHS":
		return frequency * 30
	case "YEARS":
		return frequency * 365
	default:
		return 0
	}
}

// CompareFrequencies compares two frequencies, converting to days when types differ.
func CompareFrequencies(frequency1 int, frequencyType1 string, frequency2 int, frequencyType2 string) int {
	if frequencyType1 == frequencyType2 {
		if frequency1 < frequency2 {
			return -1
		}
		if frequency1 > frequency2 {
			return 1
		}
		return 0
	}
	d1 := FrequencyToDays(frequency1, frequencyType1)
	d2 := FrequencyToDays(frequency2, frequencyType2)
	if d1 < d2 {
		return -1
	}
	if d1 > d2 {
		return 1
	}
	return 0
}
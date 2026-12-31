package api

// FormatLocalTime serializes a time as an array [hour, minute, second].
func FormatLocalTime(hour, minute, second int) []int {
	return []int{hour, minute, second}
}

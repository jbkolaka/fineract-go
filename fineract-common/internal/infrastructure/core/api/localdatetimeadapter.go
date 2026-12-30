package api

// FormatLocalDateTime serializes a date-time as an array
// [year, month, day, hour, minute, second].
func FormatLocalDateTime(year, month, day, hour, minute, second int) []int {
	return []int{year, month, day, hour, minute, second}
}

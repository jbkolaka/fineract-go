package api

// FormatLocalDate serializes a date as an array [year, month, day].
func FormatLocalDate(year, month, day int) []int {
	return []int{year, month, day}
}

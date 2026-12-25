package color

// ExpandShortHex returns "#rgb" as "#rrggbb". It returns other values as they are.
func ExpandShortHex(value string) string {
	if len(value) != 4 || !IsHexColor(value) {
		return value
	}
	return string([]byte{'#', value[1], value[1], value[2], value[2], value[3], value[3]})
}

// IsHexColor reports whether value is a safe three- or six-digit hex color.
func IsHexColor(value string) bool {
	if len(value) != 4 && len(value) != 7 {
		return false
	}
	if value[0] != '#' {
		return false
	}
	for i := 1; i < len(value); i++ {
		c := value[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

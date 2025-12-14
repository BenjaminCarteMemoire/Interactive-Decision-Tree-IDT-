package tools

func ArrayContains[T comparable](arr []T, i T) bool {
	for _, item := range arr {
		if i == item {
			return true
		}
	}
	return false
}

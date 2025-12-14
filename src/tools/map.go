package tools

func MapMerge(first, second map[string]any) map[string]any {

	out := make(map[string]any)
	for k, v := range first {
		out[k] = v
	}
	for k, v := range second { // Overwrite first ones.
		out[k] = v
	}

	return out

}

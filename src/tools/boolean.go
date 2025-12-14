package tools

func ConvertToBool(boolean any) bool {

	switch boolean.(type) {
	case bool:
		return boolean.(bool)
	case string:
		keywords := []string{"yes", "oui", "Y", "O", " y ", " o ", " Y ", " O ", " Y", " y", " O", " o", "Y ", "y ", "O ", "o "}
		return ArrayContains(keywords, boolean.(string))
	default:
		return false
	}

}

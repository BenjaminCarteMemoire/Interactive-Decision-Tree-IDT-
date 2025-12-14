package common

func GetTableValue[T comparable](table *map[string]T, key string) any {
	if t, ok := (*table)[key]; ok {
		return t
	}
	return (*table)["_"]
}

var LOCALE = map[string]string{

	// Default,
	"_": "en_US",

	// English
	"en_US":   "en_US",
	"en":      "en_US",
	"us":      "en_US",
	"english": "en_US",
	"English": "en_US",

	// French
	"fr_FR":    "fr_FR",
	"fr":       "fr_FR",
	"FR":       "fr_FR",
	"france":   "fr_FR",
	"francais": "fr_FR",
	"France":   "fr_FR",
	"Francais": "fr_FR",
}

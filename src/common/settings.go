package common

const INTERNAL_MAP_KEY string = "_internal"
const COMPOSITE_SEPARATOR string = "+"

var settings = map[string]any{
	"back_button": false,
	"visual_tree": false,
	"locale":      "en_US",
}

// GetSetting return nil or the setting if found.
func GetSetting(setting_key string) any {

	return settings[setting_key]

}
func SetSetting(setting_key string, value any) { settings[setting_key] = value }

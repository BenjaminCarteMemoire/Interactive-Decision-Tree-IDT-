package types

import (
	common2 "InteractiveDecisionTree/src/common"
	"InteractiveDecisionTree/src/tools"
	"regexp"
)

type Option struct {
}

func (o Option) GetType() string { return "option" }
func (o Option) GetDefaultArgs() map[string]any {
	return map[string]any{}
}

func (o Option) AddTextElement(s string) {
	return // Not used in Options.
}

func (o *Option) ExecuteOption(option *string, value *string) {

	// SETVAR
	re := regexp.MustCompile(`^Set%([A-Za-z0-9_]+)$`)
	match := re.FindStringSubmatch(*option)

	if len(match) > 0 {
		common2.Vars.SetVar(match[1], *value)
		return
	}

	// BackOption
	if *option == "BackButton" || *option == "BoutonRetour" {
		common2.SetSetting("back_button", tools.ConvertToBool(*value))
		return
	}

	// VisualTree
	if *option == "VisualTree" || *option == "ArbreVisuel" {
		common2.SetSetting("visual_tree", tools.ConvertToBool(*value))
		return
	}

	// Locale
	if *option == "Locale" || *option == "Langue" || *option == "Region" {
		common2.SetSetting("locale", common2.GetTableValue(&common2.LOCALE, *value))
		return
	}
}

func FindPatternForOption(tree *map[string]common2.Node, line *string, current_type *string, current_key *string) bool {

	re := regexp.MustCompile(`^@([A-Za-z0-9_%]+):"(.*)"$`)
	matches := re.FindStringSubmatch(*line)

	if len(matches) <= 2 {
		return false
	}

	o := Option{}
	*current_key = matches[1]
	*current_type = o.GetType()
	o.ExecuteOption(current_key, &matches[2])

	// Clear option because on a single line.
	*current_key = ""
	*current_type = ""

	return true

}

package tags

import (
	"InteractiveDecisionTree/src/common"
)

var TagsFuncList = []func(
	*string, // Tag name
	*[]string, // Mandatory params
	*map[string]any, // Args
) string{
	ReplaceTagBold,
	ReplaceTagItalic,
}

func IsTheRightTag(tag common.Tag, current_tag_name string) bool {

	if tag.GetName() == current_tag_name {
		return true
	}

	good_tag := false
	for _, tag_alias := range tag.GetAlias() {
		if tag_alias == current_tag_name {
			good_tag = true
			break
		}
	}

	return good_tag

}

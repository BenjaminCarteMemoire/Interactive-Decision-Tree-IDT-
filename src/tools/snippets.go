package tools

import (
	common2 "InteractiveDecisionTree/src/common"
	"InteractiveDecisionTree/src/tags"
	"regexp"
	"strings"
)

func ParseArgs(s string) map[string]any {

	args := map[string]any{}
	pattern := `(\w+)\s*:\s*"([^"]*)"`

	re := regexp.MustCompile(pattern)
	matches := re.FindAllStringSubmatch(s, -1)

	for _, match := range matches {
		args[match[1]] = match[2]
	}

	return args

}

func ParseVars(s string) string {

	re := regexp.MustCompile(`%[A-Za-z0-9_]+`)
	s = re.ReplaceAllStringFunc(s, func(match string) string {
		return common2.Vars.GetVar(match).(string)
	})

	return s

}

func ParseTags(s string) string {
	if s == "" {
		return s
	}

	re_tag_form := regexp.MustCompile(`\{(.*?)\}`)
	s = re_tag_form.ReplaceAllStringFunc(s, func(match_tag_form string) string {

		inside := match_tag_form[1 : len(match_tag_form)-1] // Remove brackets.

		re_name_args := regexp.MustCompile(`^([A-Za-z0-9_]+)\s*,\s*(.*)$`)
		match_name_args := re_name_args.FindStringSubmatch(inside)

		if len(match_name_args) < 2 {
			return ""
		}

		match_name_args[2] = strings.TrimSpace(match_name_args[2])

		re_mandatory_args := regexp.MustCompile(`^"([\s\S]*)"$`)
		match_mandatory_args := re_mandatory_args.FindStringSubmatch(match_name_args[2])

		mandatory_params := []string{}
		if len(match_mandatory_args) > 1 {
			mandatory_params = []string{match_mandatory_args[1]}
		}

		args := ParseArgs(match_name_args[2])

		for _, t := range tags.TagsFuncList {

			response := t(&match_name_args[1], &mandatory_params, &args)
			if response != "" {
				return response
			}

		}

		return ""

	})

	return s

}

func ParseCompositeTags(s string) string {

	blocks := strings.Split(s, common2.COMPOSITE_SEPARATOR)
	tag_line := ""

	for i, block := range blocks {
		block = strings.TrimSpace(block)
		block = ParseVars(block)

		tag_line = ParseTags(block)

		if len(blocks) > i {
			common2.Vars.SetVarInternal(tag_line)
		}
	}

	return tag_line
}

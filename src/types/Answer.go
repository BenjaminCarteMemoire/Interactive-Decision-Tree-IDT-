package types

import (
	"InteractiveDecisionTree/src/common"
	tools2 "InteractiveDecisionTree/src/tools"
	"encoding/json"
	"regexp"
)

type Answer struct {
	args map[string]any
	to   string
}

func (a Answer) GetType() string { return "answer" }
func (a Answer) GetDefaultArgs() map[string]any {
	return map[string]any{
		"color_preset":       "none",
		"color":              "green",
		"border-color":       "border-green",
		"hover-color":        "hover-green",
		"hover-border-color": "hover-border-green",
		"icon":               "",
	}
}

func (a Answer) AddTextElement(text string) { return } // Not used in answers.

func (a Answer) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Args map[string]any `json:"args"`
		To   string         `json:"to"`
	}{
		Args: a.args,
		To:   a.to,
	})
}

func FindPatternForAnswer(tree *map[string]common.Node, line *string, current_type *string, current_key *string) bool {

	if *current_type != "question" { // Cannot be an answer without a question before.
		return false
	}

	re := regexp.MustCompile(`^\|(.+)\|\s*=\s*"([^"]+)"$`)
	matches := re.FindStringSubmatch(*line)

	if len(matches) <= 2 {
		return false
	}

	a := Answer{}
	args := tools2.ParseArgs(matches[1])
	args["title"] = tools2.ParseVars(args["title"].(string))

	a.args = tools2.MapMerge(a.GetDefaultArgs(), args)
	a.to = matches[2]

	q := (*tree)[*current_key].(*Question)
	q.AddAnswer(&a)

	return true

}

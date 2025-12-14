package types

import (
	common2 "InteractiveDecisionTree/src/common"
	tools2 "InteractiveDecisionTree/src/tools"
	"encoding/json"
	"regexp"
)

type Question struct {
	args    map[string]any
	text    string
	answers []Answer
}

func (q Question) GetType() string { return "question" }
func (q Question) GetDefaultArgs() map[string]any {

	return map[string]any{
		"image_url":   "",
		"back_button": common2.GetSetting("back_button"),
	}

}
func (q *Question) AddTextElement(text string) { common2.AddTextToNode(&q.text, text) }

func (q *Question) AddAnswer(a *Answer) {

	q.answers = append(q.answers, *a)

}

func (q Question) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type    string         `json:"type"`
		Args    map[string]any `json:"args"`
		Text    string         `json:"text"`
		Answers []Answer       `json:"answers"`
	}{
		Type:    q.GetType(),
		Args:    q.args,
		Text:    q.text,
		Answers: q.answers,
	})
}

func FindPatternForQuestion(tree *map[string]common2.Node, line *string, current_type *string, current_key *string) bool {

	re := regexp.MustCompile(`^<"([^"]+)",\s*(.*)>$`)
	matches := re.FindStringSubmatch(*line)

	if len(matches) <= 2 {
		return false // Not found or incomplete.
	}

	q := Question{}
	*current_key = matches[1]
	*current_type = q.GetType()
	args := tools2.ParseArgs(matches[2])

	q.args = tools2.MapMerge(q.GetDefaultArgs(), args)
	q.args["back_button"] = tools2.ConvertToBool(q.args["back_button"])
	q.answers = []Answer{}
	q.text = ""

	(*tree)[*current_key] = &q

	return true

}

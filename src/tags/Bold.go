package tags

import (
	"fmt"
	"strconv"
)

type Bold struct {
}

func (b Bold) GetName() string {
	return "bold"
}

func (b Bold) GetAlias() []string {
	return []string{"B", "gras", "G"}
}

func (b Bold) GetDefaultArgs() map[string]any {
	return map[string]any{} // Not necessary here.
}

func ReplaceTagBold(tag_name *string, mandatory_params *[]string, args *map[string]any) string {

	b := Bold{}
	if !IsTheRightTag(&b, *tag_name) {
		return ""
	}

	if len(*mandatory_params) == 0 {
		return ""
	}

	text := (*mandatory_params)[0]
	if text == "" {
		return ""
	}

	any_weight, ok := (*args)["weight"]
	weight := 0
	if !ok {
		weight = 700
	} else {
		if w, err := strconv.Atoi(any_weight.(string)); err == nil {
			weight = w
		}
	}

	return fmt.Sprintf(`<span class="IDT_tag_bold" style="--IDT-bold: %d;">%s</span>`, weight, text)

}

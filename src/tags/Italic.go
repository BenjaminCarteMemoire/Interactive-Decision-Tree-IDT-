package tags

import (
	"fmt"
)

type Italic struct {
}

func (i Italic) GetName() string {
	return "italic"
}

func (i Italic) GetAlias() []string {
	return []string{"I", "italique"}
}

func (i Italic) GetDefaultArgs() map[string]any {
	return map[string]any{} // Not necessary here.
}

func ReplaceTagItalic(tag_name *string, mandatory_params *[]string, args *map[string]any) string {

	i := Italic{}
	if !IsTheRightTag(&i, *tag_name) {
		return ""
	}

	if len(*mandatory_params) == 0 {
		return ""
	}

	text := (*mandatory_params)[0]
	if text == "" {
		return ""
	}

	return fmt.Sprintf(`<span class="IDT_tag_italic">%s</span>`, text)

}

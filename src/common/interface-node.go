package common

type Node interface {
	GetType() string
	GetDefaultArgs() map[string]any
	AddTextElement(string)
}

func AddTextToNode(node_field_text *string, new_text string) {

	*node_field_text += new_text

}

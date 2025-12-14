package common

type Internal struct {
	Start       string `json:"start"`
	Visual_tree bool   `json:"visual_tree"`
	Locale      string `json:"locale"`
}

func (i Internal) GetType() string {
	return "internal"
}

func (i Internal) GetDefaultArgs() map[string]any {
	return nil
}

func (i Internal) AddTextElement(s string) {
	return
}

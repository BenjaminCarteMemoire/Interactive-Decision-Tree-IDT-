package parser

import (
	common2 "InteractiveDecisionTree/src/common"
	"InteractiveDecisionTree/src/tools"
	"InteractiveDecisionTree/src/types"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Parser struct {
	file_name  string
	file_lines []string
	tree       map[string]common2.Node
}

func NewParser(file_name string) *Parser {
	return &Parser{file_name: file_name, tree: make(map[string]common2.Node)}
}

func (p *Parser) ReadFile() {

	data, err := os.ReadFile(p.file_name)
	if err != nil {
		fmt.Println("Error reading file :", p.file_name, err)
		os.Exit(1)
	}

	conv := string(data)
	p.file_lines = strings.Split(strings.TrimSpace(conv), "\n")

}

func (p *Parser) Parse() {

	// Define vars and read file.
	p.ReadFile()
	var current_key string = ""
	var current_type string = ""
	var can_pass bool = false

	internal := common2.Internal{}

	for _, line := range p.file_lines {

		line = strings.TrimSpace(line)

		// If it's an empty line or a comment line, ignore it.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Foreach types -> Find Pattern function
		for _, t := range types.TypesFuncList {

			found := t(&p.tree, &line, &current_type, &current_key)
			if found {
				can_pass = true
				break
			}

		}

		// Found our type, no need more.
		if can_pass {
			can_pass = false
			continue
		}

		// End of line block.
		if strings.HasPrefix(line, "-") {
			current_key = ""
			current_type = ""
			continue
		}

		if current_key != "" {
			line = tools.ParseCompositeTags(line)
			p.tree[current_key].AddTextElement(line + "\n")
		}

	}

	internal.Start = "start"
	internal.Visual_tree = common2.GetSetting("visual_tree").(bool)
	internal.Locale = common2.GetSetting("locale").(string)
	p.tree[common2.INTERNAL_MAP_KEY] = internal

}

func (p *Parser) ToJSON() string {

	data, err := json.MarshalIndent(p.tree, "", "  ")
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return string(data)

}

func (p *Parser) ToJSONFile() {

	file, err := os.Create(strings.Replace(p.file_name, ".idt", "", 1) + ".json")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", " ")
	enc.Encode(p.tree)

}

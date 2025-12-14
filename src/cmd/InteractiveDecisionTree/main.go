package main

import (
	"InteractiveDecisionTree/src/parser"
	"fmt"
)

func main() {

	p := parser.NewParser("examples/tree.idt")
	p.Parse()
	fmt.Println(p.ToJSON())
	p.ToJSONFile()

}

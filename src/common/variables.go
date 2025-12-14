package common

import (
	"strconv"
	"strings"
)

type Variable struct {
	internal_var_count int
	vars               map[string]any
}

func NewVariable() *Variable {
	return &Variable{internal_var_count: 1, vars: make(map[string]any)}
}

func (v Variable) GetVar(name string) any {

	if strings.HasPrefix(name, "%") {
		name = name[1:]
	}

	return v.vars[name]
}

func (v *Variable) SetVar(name string, value any) {

	v.vars[name] = value

}

func (v *Variable) SetVarInternal(value any) {

	v.vars[strconv.Itoa(v.internal_var_count)] = value
	v.internal_var_count++

}

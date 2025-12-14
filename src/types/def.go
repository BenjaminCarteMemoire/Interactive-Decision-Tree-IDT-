package types

import (
	"InteractiveDecisionTree/src/common"
)

var TypesFuncList = []func(
	*map[string]common.Node, // Tree
	*string, // Current line
	*string, // Current type
	*string, // Current key
) bool{
	FindPatternForQuestion,
	FindPatternForAnswer,
	FindPatternForOption,
}

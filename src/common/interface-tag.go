package common

type Tag interface {
	GetName() string
	GetAlias() []string
	GetDefaultArgs() map[string]any
}

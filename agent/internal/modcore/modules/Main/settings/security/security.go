package security

import (
	"Billy/agent/internal/modcore/handler"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "security",
		Preview:     "Security_module.Preview",
		Description: "Security_module.Description",
	}
	return m
}

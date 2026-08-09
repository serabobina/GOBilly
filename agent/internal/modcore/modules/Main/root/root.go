package root

import (
	"Billy/agent/internal/modcore/handler"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "start",
		Preview:     "Root_module.Preview",
		Description: "Root_module.Description",
		Command:     "/start",
	}

	return m
}

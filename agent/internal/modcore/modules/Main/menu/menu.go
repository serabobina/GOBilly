package menu

import (
	"Billy/agent/internal/modcore/handler"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "menu",
		Preview:     "Menu_module.Preview",
		Description: "Menu_module.Description",
	}
	return m
}

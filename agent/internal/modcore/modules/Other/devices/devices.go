package devices

import (
	"Billy/agent/internal/modcore/handler"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "devices",
		Preview:     "Devices_module.Preview",
		Description: "Devices_module.Description",
	}
	return m
}

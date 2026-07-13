package root

import (
	"Billy/agent/internal/modcore/registry"
	"Billy/agent/internal/modcore/types"
)

var RootModule = &types.Module{
	Name:        "root",
	Preview:     "Root_module.Preview",
	Description: "Root_module.Description",
	Command:     "/start",
}

func InitModule() {
	RootModule.Handle()

	registry.RegisterModule(RootModule)
}

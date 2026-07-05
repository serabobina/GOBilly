package root

import (
	"Billy/agent/internal/modcore/registry"
	"Billy/agent/internal/modcore/types"
)

var RootModule = &types.Module{
	Name:        "root",
	Preview:     "Root",
	Description: "Root module",
	Command:     "/start",
}

func InitModule() {
	registry.RegisterModule(*RootModule)
}

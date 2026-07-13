package security

import (
	"Billy/agent/internal/modcore/modules/Main/settings"
	"Billy/agent/internal/modcore/registry"
	"Billy/agent/internal/modcore/types"
)

var Security_module = &types.Module{
	Name:        "security",
	Preview:     "Security_module.Preview",
	Description: "Security_module.Description",
	Parent:      settings.Settings_module,
}

func InitModule() {
	Security_module.Handle()

	registry.RegisterModule(Security_module)
}

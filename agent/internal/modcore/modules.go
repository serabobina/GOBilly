package modcore

// Available modules
import (
	"Billy/agent/internal/modcore/modules/Main/menu"
	"Billy/agent/internal/modcore/modules/Main/root"
	"Billy/agent/internal/modcore/modules/Main/settings"
	"Billy/agent/internal/modcore/modules/Main/settings/security"
)

func RegisterModules() {
	// RULE: Initialize child modules BEFORE parent modules.
	// Each module registers itself with its parent via .Handle(),
	// so parents must be initialized after all children are attached.
	security.InitModule()
	settings.InitModule()
	menu.InitModule()
	root.InitModule()
}

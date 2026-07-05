package modcore

// Available modules
import (
	"Billy/agent/internal/modcore/modules/Main/menu"
	"Billy/agent/internal/modcore/modules/Main/root"
)

func RegisterModules() {
	// RULE: Initialize child modules BEFORE parent modules.
	// Each module registers itself with its parent via .Handle(),
	// so parents must be initialized after all children are attached.
	menu.InitModule()
	root.InitModule()
}

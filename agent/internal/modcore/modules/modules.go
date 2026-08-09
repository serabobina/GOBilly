package modules

// Available modules
import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/Main/menu"
	"Billy/agent/internal/modcore/modules/Main/root"
	"Billy/agent/internal/modcore/modules/Main/settings"
	"Billy/agent/internal/modcore/modules/Main/settings/security"
	"Billy/agent/internal/modcore/modules/Main/settings/security/logs"
	"Billy/agent/internal/modcore/modules/Main/settings/security/users"
	"Billy/agent/internal/modcore/modules/system"
	"Billy/domain/controlChannel"
)

func Init(h *handler.Handler) {
	rootModule := root.GetModule()
	menuModule := menu.GetModule()
	settingsModule := settings.GetModule()
	securityModule := security.GetModule()
	logsModule := logs.GetModule()
	usersModule := users.GetModule()
	systemModule := system.GetModule()

	rootModule.AddChildModule(menuModule)
	menuModule.AddChildModule(settingsModule)
	settingsModule.AddChildModule(securityModule)
	securityModule.AddChildModule(logsModule)
	securityModule.AddChildModule(usersModule)
	menuModule.AddChildModule(systemModule)

	h.Registry.RootModule = rootModule

	h.Registry.RegisterModule(rootModule)
	h.Registry.RegisterModule(menuModule)
	h.Registry.RegisterModule(settingsModule)
	h.Registry.RegisterModule(securityModule)
	h.Registry.RegisterModule(logsModule)
	h.Registry.RegisterModule(usersModule)
	h.Registry.RegisterModule(systemModule)

	InitIndependents(h)
}

func InitIndependents(h *handler.Handler) {
	closeFunc := &handler.CallbackFunction{
		Name: "menu:close",
		Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
			return deps.ControlChannel.DeleteMessage(cd.MessageID, cd.ChatID)
		},
	}
	h.Registry.RegisterCallbackFunction(closeFunc)
}

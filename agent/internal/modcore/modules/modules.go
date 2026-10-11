package modules

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/Main/menu"
	"Billy/agent/internal/modcore/modules/Main/root"
	"Billy/agent/internal/modcore/modules/Main/settings"
	"Billy/agent/internal/modcore/modules/Main/settings/security"
	"Billy/agent/internal/modcore/modules/Main/settings/security/logs"
	"Billy/agent/internal/modcore/modules/Main/settings/security/users"
	"Billy/agent/internal/modcore/modules/Other/devices"
	"Billy/agent/internal/modcore/modules/Other/devices/camera"
	"Billy/agent/internal/modcore/modules/Other/devices/keyboard"
	"Billy/agent/internal/modcore/modules/Other/devices/microphone"
	"Billy/agent/internal/modcore/modules/Other/devices/mouse"
	"Billy/agent/internal/modcore/modules/Other/devices/screen"
	"Billy/agent/internal/modcore/modules/Other/files"
	"Billy/agent/internal/modcore/modules/Other/system"
	"Billy/domain/controlChannel"
	"context"
)

func Init(h *handler.Handler) {
	rootModule := root.GetModule()
	menuModule := menu.GetModule()
	devicesModule := devices.GetModule()
	keyboardModule := keyboard.GetModule()
	mouseModule := mouse.GetModule()
	screenModule := screen.GetModule()
	microphoneModule := microphone.GetModule()
	cameraModule := camera.GetModule()
	settingsModule := settings.GetModule()
	securityModule := security.GetModule()
	logsModule := logs.GetModule()
	usersModule := users.GetModule()
	systemModule := system.GetModule()
	filesModule := files.GetModule()

	rootModule.AddChildModule(menuModule)
	menuModule.AddChildModule(devicesModule)
	devicesModule.AddChildModule(keyboardModule)
	devicesModule.AddChildModule(mouseModule)
	devicesModule.AddChildModule(screenModule)
	devicesModule.AddChildModule(microphoneModule)
	devicesModule.AddChildModule(cameraModule)
	menuModule.AddChildModule(settingsModule)
	settingsModule.AddChildModule(securityModule)
	securityModule.AddChildModule(logsModule)
	securityModule.AddChildModule(usersModule)
	menuModule.AddChildModule(systemModule)
	menuModule.AddChildModule(filesModule)

	h.Registry.RootModule = rootModule

	h.Registry.RegisterModule(rootModule)
	h.Registry.RegisterModule(menuModule)
	h.Registry.RegisterModule(devicesModule)
	h.Registry.RegisterModule(keyboardModule)
	h.Registry.RegisterModule(mouseModule)
	h.Registry.RegisterModule(screenModule)
	h.Registry.RegisterModule(microphoneModule)
	h.Registry.RegisterModule(cameraModule)
	h.Registry.RegisterModule(settingsModule)
	h.Registry.RegisterModule(securityModule)
	h.Registry.RegisterModule(logsModule)
	h.Registry.RegisterModule(usersModule)
	h.Registry.RegisterModule(systemModule)
	h.Registry.RegisterModule(filesModule)

	InitIndependents(h)
}

func InitIndependents(h *handler.Handler) {
	closeFunc := &handler.CallbackFunction{
		Name: "menu:close",
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
			return deps.ControlChannel.DeleteMessage(cd.MessageID, cd.ChatID)
		},
	}
	cancelTextCaptureFunc := &handler.CallbackFunction{
		Name: "menu:canceltextcapture",
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
			h.Registry.StopTextCapture(cd.ChatID)
			deps.ControlChannel.DeleteMessage(cd.MessageID, cd.ChatID)

			return deps.ControlChannel.SendMessage(controlChannel.Message{
				ChatID: cd.ChatID,
				Text:   i18n.T("Handler.Capture.Exited"),
			})
		},
	}
	cancelFileCaptureFunc := &handler.CallbackFunction{
		Name: "menu:cancelfilecapture",
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
			h.Registry.StopFileCapture(cd.ChatID)
			deps.ControlChannel.DeleteMessage(cd.MessageID, cd.ChatID)

			return deps.ControlChannel.SendMessage(controlChannel.Message{
				ChatID: cd.ChatID,
				Text:   i18n.T("Handler.Capture.Exited"),
			})
		},
	}

	h.Registry.RegisterCallbackFunction(closeFunc)
	h.Registry.RegisterCallbackFunction(cancelTextCaptureFunc)
	h.Registry.RegisterCallbackFunction(cancelFileCaptureFunc)
}

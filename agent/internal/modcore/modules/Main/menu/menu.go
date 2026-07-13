package menu

import (
	"Billy/agent/internal/modcore/modules/Main/root"
	"Billy/agent/internal/modcore/registry"
	"Billy/agent/internal/modcore/types"
	"Billy/pkg/controlChannel"
)

var Menu_module = &types.Module{
	Name:        "menu",
	Preview:     "Menu_module.Preview",
	Description: "Menu_module.Description",
	Parent:      root.RootModule,
}

var About_function = types.CallbackFunction{
	Name:    "about",
	Preview: "Menu_module.About_function.Preview",
	Handler: About,
	Parent:  Menu_module,
}

func About(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error {
	about_message := controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   "This mesage is about cucumber.",
	}
	cc.SendMessage(about_message)
	return nil
}

func InitModule() {
	Menu_module.Handle()
	About_function.Handle()

	registry.RegisterModule(Menu_module)
	registry.RegisterCallbackFunction(About_function)
}

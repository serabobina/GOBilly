package menu

import (
	"Billy/agent/internal/controlChannel"
	"Billy/agent/internal/modcore/handler"
)

var Menu_module = handler.Module{
	Name:        "menu",
	Preview:     "Menu",
	Description: "Menu module",
}

var About_function = handler.CallbackFunction{
	Name:     "about",
	Preview:  "About",
	Callback: About,
	Parent:   &Menu_module,
}

func About(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error {
	about_message := controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   "This mesage is about cucumber.",
	}
	cc.SendMessage(about_message)
	return nil
}

func RegisterModule() {
	Menu_module.Handle()
	About_function.Handle()
}

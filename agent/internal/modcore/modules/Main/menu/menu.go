package menu

import (
	"Billy/agent/internal/modcore/modules/Main/root"
	"Billy/agent/internal/modcore/registry"
	"Billy/agent/internal/modcore/types"
	"Billy/pkg/controlChannel"
)

var Menu_module = types.Module{
	Name:        "menu",
	Preview:     "Menu",
	Description: "Menu module",
	Parent:      root.RootModule,
}

var About_function = types.CallbackFunction{
	Name:    "about",
	Preview: "About",
	Handler: About,
	Parent:  &Menu_module,
}

var Author_function = types.DocFunction{
	Name:          "author",
	Preview:       "Author",
	Documentation: "This func show you the author. Syntax: /author",
	Parent:        &Menu_module,
	Command:       "/author",
	Handler:       Author,
}

func About(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error {
	about_message := controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   "This mesage is about cucumber.",
	}
	cc.SendMessage(about_message)
	return nil
}

func Author(cc controlChannel.ControlChannel, argc []string, md controlChannel.MessageData) error {
	author_message := controlChannel.Message{
		ChatID: md.ChatID,
		Text:   "The author is SeRaBoBiNa...",
	}
	cc.SendMessage(author_message)
	return nil
}

func InitModule() {
	Menu_module.Handle()
	About_function.Handle()
	Author_function.Handle()

	registry.RegisterModule(Menu_module)
	registry.RegisterCallbackFunction(About_function)
	registry.RegisterDocFunction(Author_function)
}

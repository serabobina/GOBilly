package settings

import (
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/modules/Main/menu"
	"Billy/agent/internal/modcore/registry"
	"Billy/agent/internal/modcore/types"
	"Billy/pkg/controlChannel"
	"fmt"
)

var Settings_module = &types.Module{
	Name:        "settings",
	Preview:     "Settings_module.Preview",
	Description: "Settings_module.Description",
	Parent:      menu.Menu_module,
}

var Language_function = types.CallbackFunction{
	Name:    "language",
	Preview: "Settings_module.Language_function.Preview",
	Handler: language_function_callback_handler,
	Parent:  Settings_module,
}

func language_function_callback_handler(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error {
	locales_text := ""

	for _, l := range i18n.Available {
		locales_text = locales_text + l + "\n"
	}

	msg_text := fmt.Sprintf(i18n.T("Settings_module.Language_function.Description"), i18n.GetCurrent(), locales_text)

	msg := controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   msg_text,
	}
	return cc.SendMessage(msg)
}

var Language_command = registry.Command{
	Name:    Language_function.Name,
	Command: "/language",
	Handler: language_function_command_handler,
}

func language_function_command_handler(cc controlChannel.ControlChannel, args []string, md controlChannel.MessageData) error {
	if len(args) != 1 {
		return fmt.Errorf(i18n.T("Errors.InvalidArgs"), args)
	}

	lang := args[0]

	exists := false
	for _, l := range i18n.Available {
		if l == lang {
			exists = true
		}
	}

	if !exists {
		return fmt.Errorf("No such language")
	}

	i18n.SetLanguage(lang)

	msg := controlChannel.Message{
		ChatID: md.ChatID,
		Text:   i18n.T("Settings_module.Language_function.LanguageSuccessfullyChanged"),
	}

	return cc.SendMessage(msg)
}

func InitModule() {
	Settings_module.Handle()
	Language_function.Handle()

	registry.RegisterModule(Settings_module)
	registry.RegisterCallbackFunction(Language_function)
	registry.RegisterCommand(Language_command)
}

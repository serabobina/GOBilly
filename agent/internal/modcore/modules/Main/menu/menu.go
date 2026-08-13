package menu

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"context"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "menu",
		Preview:     "Menu_module.Preview",
		Description: "Menu_module.Description",
	}

	aboutFunc := &handler.CallbackFunction{
		Name:    "about",
		Preview: "Menu_module.About_function.Preview",
		Handler: about_function_handler,
	}

	m.AddCallbackFunction(aboutFunc)

	return m
}

func about_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {

	msg := controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Menu_module.About_function.Message"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, msg)
}

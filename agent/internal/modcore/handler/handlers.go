package handler

import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/i18n"
	"Billy/domain/controlChannel"
	"fmt"
)

func ModuleHandler(h *Handler, deps *dependies.Dependies, i InvokeData, m *Module) error {
	module_buttons := []controlChannel.Button{}

	for _, md := range m.Modules {
		button := controlChannel.Button{
			Name:    md.Name,
			Preview: i18n.T(md.Preview),
		}
		module_buttons = append(module_buttons, button)
	}

	for _, df := range m.DocFunctions {
		button := controlChannel.Button{
			Name:    df.Name,
			Preview: i18n.T(df.Preview),
		}
		module_buttons = append(module_buttons, button)
	}

	for _, cf := range m.CallbackFunctions {
		button := controlChannel.Button{
			Name:    cf.Name,
			Preview: i18n.T(cf.Preview),
		}
		module_buttons = append(module_buttons, button)
	}

	if m.Parent != nil {
		back_button := controlChannel.Button{
			Name:    m.Parent.BackName,
			Preview: i18n.T("Common.Back"),
		}
		module_buttons = append(module_buttons, back_button)
	}

	module_markup := controlChannel.ReplyMarkup{
		Buttons: module_buttons,
	}

	text := fmt.Sprintf("%s\n\n%s", i18n.T(m.Preview), i18n.T(m.Description))
	module_message := controlChannel.Message{
		ChatID:      i.ChatID,
		Text:        text,
		ReplyMarkup: &module_markup,
	}

	if i.IsCallback {
		return deps.ControlChannel.EditMessage(i.MessageID, module_message)
	} else {
		return deps.ControlChannel.SendMessage(module_message)
	}
}

func DocFunctionHandler(h *Handler, deps *dependies.Dependies, i InvokeData, df *DocFunction) error {
	docFunction_message := controlChannel.Message{
		ChatID: i.ChatID,
		Text:   i18n.T(df.Documentation),
	}

	return deps.ControlChannel.EditMessage(i.MessageID, docFunction_message)

}

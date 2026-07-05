package handler

import (
	"Billy/agent/internal/modcore/types"
	"Billy/pkg/controlChannel"
)

func ModuleHandler(cc controlChannel.ControlChannel, i types.InvokeData, m *types.Module) error {
	module_buttons := []controlChannel.Button{}

	for _, md := range m.Modules {
		button := controlChannel.Button{
			Name:    md.Name,
			Preview: md.Preview,
		}
		module_buttons = append(module_buttons, button)
	}

	for _, df := range m.DocFunctions {
		button := controlChannel.Button{
			Name:    df.Name,
			Preview: df.Preview,
		}
		module_buttons = append(module_buttons, button)
	}

	for _, cf := range m.CallbackFunctions {
		button := controlChannel.Button{
			Name:    cf.Name,
			Preview: cf.Preview,
		}
		module_buttons = append(module_buttons, button)
	}

	if m.Parent != nil {
		back_button := controlChannel.Button{
			Name:    m.BackName,
			Preview: "back",
		}
		module_buttons = append(module_buttons, back_button)
	}

	module_markup := controlChannel.ReplyMarkup{
		Buttons: module_buttons,
	}
	module_message := controlChannel.Message{
		ChatID:      i.ChatID,
		Text:        m.Description,
		ReplyMarkup: &module_markup,
	}
	if err := cc.SendMessage(module_message); err != nil {
		return err
	}
	return nil
}

func DocFunctionHandler(cc controlChannel.ControlChannel, i types.InvokeData, df *types.DocFunction) error {
	module_message := controlChannel.Message{
		ChatID: i.ChatID,
		Text:   df.Documentation,
	}
	if err := cc.SendMessage(module_message); err != nil {
		return err
	}
	return nil
}

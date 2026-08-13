package handler

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/domain/controlChannel"
	"context"
	"fmt"
)

func ModuleSample(ctx context.Context, h *Handler, deps *dependencies.Dependencies, i InvokeData, m *Module) error {
	var all_buttons []controlChannel.Button

	for _, md := range m.Modules {
		button := controlChannel.Button{
			Name:    md.Name,
			Preview: i18n.T(md.Preview),
		}
		all_buttons = append(all_buttons, button)
	}

	for _, cf := range m.CallbackFunctions {
		button := controlChannel.Button{
			Name:    cf.Name,
			Preview: i18n.T(cf.Preview),
		}
		all_buttons = append(all_buttons, button)
	}

	for _, df := range m.DocFunctions {
		button := controlChannel.Button{
			Name:    df.Name,
			Preview: i18n.T(df.Preview),
		}
		all_buttons = append(all_buttons, button)
	}

	var rows [][]controlChannel.Button
	for i := 0; i < len(all_buttons); i += 2 {
		if len(all_buttons) > 3 {
			end := i + 2
			if end > len(all_buttons) {
				end = len(all_buttons)
			}
			rows = append(rows, all_buttons[i:end])
		} else {
			rows = append(rows, []controlChannel.Button{all_buttons[i]})
			if i+1 < len(all_buttons) {
				rows = append(rows, []controlChannel.Button{all_buttons[i+1]})
			}

		}
	}

	if m.Parent != nil {
		back_button := controlChannel.Button{
			Name:    m.Parent.BackName,
			Preview: i18n.T("Common.Back"),
		}
		rows = append(rows, []controlChannel.Button{back_button})
	}

	module_markup := controlChannel.ReplyMarkup{
		Rows: rows,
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

func DocFunctionSample(ctx context.Context, h *Handler, deps *dependencies.Dependencies, i InvokeData, df *DocFunction) error {
	var rows [][]controlChannel.Button

	rows = append(rows, []controlChannel.Button{{
		Name:    df.Parent.BackName,
		Preview: i18n.T("Common.Back"),
	}})

	docFunction_message := controlChannel.Message{
		ChatID:      i.ChatID,
		Text:        i18n.T(df.Documentation),
		ReplyMarkup: &controlChannel.ReplyMarkup{Rows: rows},
	}

	return deps.ControlChannel.EditMessage(i.MessageID, docFunction_message)
}

func CallbackFunctionSample(ctx context.Context, h *Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *CallbackFunction) error {
	return cf.Handler(ctx, h, deps, cd, cf)
}

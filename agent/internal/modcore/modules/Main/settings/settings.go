package settings

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"Billy/domain/settings"
	"context"
	"fmt"
	"unicode"
	"unicode/utf8"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "settings",
		Preview:     "Settings_module.Preview",
		Description: "Settings_module.Description",
	}

	langFunc := &handler.CallbackFunction{
		Name:    "language",
		Preview: "Settings_module.Language_function.Preview",
		Handler: language_function_callback_handler,
	}
	m.AddCallbackFunction(langFunc)

	return m
}

func language_function_callback_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	var buttons []controlChannel.Button
	_, current := i18n.GetCurrent()

	for t, l := range i18n.GetAvailable() {
		if l == current {
			continue
		}

		name := fmt.Sprintf("language:%s", t)

		h.Registry.RegisterCallback(handler.Callback{
			Name: name,
			Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
				return language_changer(ctx, h, deps, cd, t, cf)
			},
		})

		buttons = append(buttons, controlChannel.Button{
			Name:    name,
			Preview: capitalize(l),
		})
	}

	markup := utils.GetDefaultKeyboard(cf.Parent.BackName)
	markup.Buttons = append(buttons, markup.Buttons...)

	msgText := i18n.Tf("Settings_module.Language_function.Description", map[string]string{
		"CurrentLanguage": capitalize(current),
	})

	msg := controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        msgText,
		ReplyMarkup: markup,
	}

	if cd.MessageID != "" {
		return deps.ControlChannel.EditMessage(cd.MessageID, msg)
	}

	return deps.ControlChannel.SendMessage(msg)
}

func language_changer(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, tag string, cf *handler.CallbackFunction) error {
	if _, exists := i18n.GetAvailable()[tag]; !exists {
		return fmt.Errorf("language %s not found", tag)
	}

	i18n.SetLanguage(tag)

	if err := deps.Settings.Update(func(s *settings.SettingsRoot) {
		s.General.Language = tag
	}); err != nil {
		return err
	}

	return language_function_callback_handler(ctx, h, deps, cd, cf)
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

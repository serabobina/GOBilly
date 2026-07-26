package settings

import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/pkg/controlChannel"
	"Billy/pkg/settings"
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

func language_function_callback_handler(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
	markup := controlChannel.ReplyMarkup{}

	_, current := i18n.GetCurrent()

	for t, l := range i18n.GetAvailable() {
		name := fmt.Sprintf("change_lang_to_%s", t)

		if l == current {
			continue
		}
		h.Registry.RegisterCallback(handler.Callback{
			Name: name,
			Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
				return language_changer(deps, cd, t)
			},
		})

		b := controlChannel.Button{
			Name:    name,
			Preview: сapitalize(l),
		}
		markup.Buttons = append(markup.Buttons, b)
	}

	msg_text := fmt.Sprintf(i18n.T("Settings_module.Language_function.Description"), сapitalize(current))

	msg := controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        msg_text,
		ReplyMarkup: &markup,
	}
	return deps.ControlChannel.SendMessage(msg)
}

func сapitalize(s string) string {
	if s == "" {
		return ""
	}

	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}

	return string(unicode.ToUpper(r)) + s[size:]
}

func language_changer(deps *dependies.Dependies, cd controlChannel.CallbackData, tag string) error {
	exists := false
	for t := range i18n.GetAvailable() {
		if t == tag {
			exists = true
		}
	}

	if !exists {
		return fmt.Errorf("No such language")
	}

	i18n.SetLanguage(tag)

	deps.Settings.Update(func(s *settings.SettingsRoot) {
		s.General.Language = tag
	})

	msg := controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   i18n.T("Settings_module.Language_function.LanguageSuccessfullyChanged"),
	}

	return deps.ControlChannel.SendMessage(msg)
}

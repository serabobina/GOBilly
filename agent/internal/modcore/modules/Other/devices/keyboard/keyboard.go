package keyboard

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "keyboard",
		Preview:     "Keyboard_module.Preview",
		Description: "Keyboard_module.Description",
	}

	pressKeyFunc := &handler.DocFunction{
		Name:          "press_key",
		Preview:       "Keyboard_module.PressKey_function.Preview",
		Documentation: "Keyboard_module.PressKey_function.Documentation",
		Command:       "/press_key",
		Handler:       pressKey_function_handler,
	}

	typeTextFunc := &handler.DocFunction{
		Name:          "type_text",
		Preview:       "Keyboard_module.TypeText_function.Preview",
		Documentation: "Keyboard_module.TypeText_function.Documentation",
		Command:       "/type_text",
		Handler:       typeText_function_handler,
	}

	blockKeyboardFunc := &handler.DocFunction{
		Name:          "block_keyboard",
		Preview:       "Keyboard_module.BlockKeyboard_function.Preview",
		Documentation: "Keyboard_module.BlockKeyboard_function.Documentation",
		Command:       "/block_keyboard",
		Handler:       blockKeyboard_function_handler,
	}

	m.AddDocFunction(pressKeyFunc)
	m.AddDocFunction(typeTextFunc)
	m.AddDocFunction(blockKeyboardFunc)

	return m
}

func pressKey_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	keys := strings.TrimSpace(cd.Args)
	if keys == "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Errors.InvalidArgs", map[string]string{
				"Args": cd.Args,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	err := deps.DevicesController.Keyboard.PressKeyCombination(keys)
	if err != nil {
		return err
	}

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Keyboard_module.PressKey_function.Success", map[string]string{
			"Keys": keys,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
	})
}

func typeText_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	text := cd.Args
	if strings.TrimSpace(text) == "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Errors.InvalidArgs", map[string]string{
				"Args": cd.Args,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	err := deps.DevicesController.Keyboard.TypeText(text)
	if err != nil {
		return err
	}

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Keyboard_module.TypeText_function.Success", map[string]string{
			"Text": text,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
	})
}

func blockKeyboard_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	secondsStr := strings.TrimSpace(cd.Args)
	seconds, err := strconv.Atoi(secondsStr)

	if err != nil || seconds <= 0 || seconds > 180 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Keyboard_module.BlockKeyboard_function.InvalidDuration"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	msg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Keyboard_module.BlockKeyboard_function.Success", map[string]string{
			"Seconds": fmt.Sprintf("%d", seconds),
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
	})

	if err != nil {
		return err
	}

	go func(durationSec int, msgID string) {
		err := deps.DevicesController.Keyboard.BlockKeyboard(true)
		if err != nil {
			deps.DevicesController.Keyboard.BlockKeyboard(false)

			deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
				ChatID: cd.ChatID,
				Text: i18n.Tf("Keyboard_module.BlockKeyboard_function.Error", map[string]string{
					"Error": err.Error(),
				}),
				ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
			})
			return
		}

		time.Sleep(time.Duration(durationSec) * time.Second)

		deps.DevicesController.Keyboard.BlockKeyboard(false)

		deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Keyboard_module.BlockKeyboard_function.Unblocked"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}(seconds, msg.MessageID)

	return nil
}

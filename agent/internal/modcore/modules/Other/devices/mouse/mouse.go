package mouse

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
		Name:        "mouse",
		Preview:     "Mouse_module.Preview",
		Description: "Mouse_module.Description",
	}

	getCoordsFunc := &handler.CallbackFunction{
		Name:    "get_coords",
		Preview: "Mouse_module.GetCoords_function.Preview",
		Handler: getCoords_function_handler,
	}

	moveCursorFunc := &handler.DocFunction{
		Name:          "move_cursor",
		Preview:       "Mouse_module.MoveCursor_function.Preview",
		Documentation: "Mouse_module.MoveCursor_function.Documentation",
		Command:       "/move_cursor",
		Handler:       moveCursor_function_handler,
	}

	leftClickFunc := &handler.CallbackFunction{
		Name:    "left_click",
		Preview: "Mouse_module.LeftClick_function.Preview",
		Handler: leftClick_function_handler,
	}

	rightClickFunc := &handler.CallbackFunction{
		Name:    "right_click",
		Preview: "Mouse_module.RightClick_function.Preview",
		Handler: rightClick_function_handler,
	}

	doubleClickFunc := &handler.CallbackFunction{
		Name:    "double_click",
		Preview: "Mouse_module.DoubleClick_function.Preview",
		Handler: doubleClick_function_handler,
	}

	mouseDownFunc := &handler.CallbackFunction{
		Name:    "mouse_down",
		Preview: "Mouse_module.MouseDown_function.Preview",
		Handler: mouseDown_function_handler,
	}

	mouseUpFunc := &handler.CallbackFunction{
		Name:    "mouse_up",
		Preview: "Mouse_module.MouseUp_function.Preview",
		Handler: mouseUp_function_handler,
	}

	freezeMouseFunc := &handler.DocFunction{
		Name:          "freeze_mouse",
		Preview:       "Mouse_module.FreezeMouse_function.Preview",
		Documentation: "Mouse_module.FreezeMouse_function.Documentation",
		Command:       "/freeze_mouse",
		Handler:       freezeMouse_function_handler,
	}

	m.AddCallbackFunction(getCoordsFunc)
	m.AddDocFunction(moveCursorFunc)
	m.AddCallbackFunction(leftClickFunc)
	m.AddCallbackFunction(rightClickFunc)
	m.AddCallbackFunction(doubleClickFunc)
	m.AddCallbackFunction(mouseDownFunc)
	m.AddCallbackFunction(mouseUpFunc)
	m.AddDocFunction(freezeMouseFunc)

	return m
}

func getCoords_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	x, y, err := deps.DevicesController.Mouse.GetPosition()
	if err != nil {
		return err
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Mouse_module.GetCoords_function.Success", map[string]string{
			"X": fmt.Sprintf("%d", x),
			"Y": fmt.Sprintf("%d", y),
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func moveCursor_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	args := strings.Fields(strings.TrimSpace(cd.Args))
	if len(args) < 2 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Errors.InvalidArgs", map[string]string{
				"Args": cd.Args,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	x, errX := strconv.Atoi(args[0])
	y, errY := strconv.Atoi(args[1])

	if errX != nil || errY != nil || x < 0 || y < 0 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Errors.InvalidArgs", map[string]string{
				"Args": cd.Args,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	err := deps.DevicesController.Mouse.MoveTo(x, y)
	if err != nil {
		return err
	}

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Mouse_module.MoveCursor_function.Success", map[string]string{
			"X": fmt.Sprintf("%d", x),
			"Y": fmt.Sprintf("%d", y),
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
	})
}

func leftClick_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	err := deps.DevicesController.Mouse.Click("left")
	if err != nil {
		return err
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Mouse_module.LeftClick_function.Success"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func rightClick_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	err := deps.DevicesController.Mouse.Click("right")
	if err != nil {
		return err
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Mouse_module.RightClick_function.Success"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func doubleClick_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	err := deps.DevicesController.Mouse.DoubleClick()
	if err != nil {
		return err
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Mouse_module.DoubleClick_function.Success"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func mouseDown_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	err := deps.DevicesController.Mouse.PressDown()
	if err != nil {
		return err
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Mouse_module.MouseDown_function.Success"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func mouseUp_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	err := deps.DevicesController.Mouse.ReleaseUp()
	if err != nil {
		return err
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Mouse_module.MouseUp_function.Success"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func freezeMouse_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	secondsStr := strings.TrimSpace(cd.Args)
	seconds, err := strconv.Atoi(secondsStr)

	if err != nil || seconds <= 0 || seconds > 180 {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Mouse_module.FreezeMouse_function.InvalidDuration"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	msg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Mouse_module.FreezeMouse_function.Success", map[string]string{
			"Seconds": fmt.Sprintf("%d", seconds),
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
	})

	if err != nil {
		return err
	}

	go func(durationSec int, msgID string) {
		err := deps.DevicesController.Mouse.BlockMouse(true)
		if err != nil {
			deps.DevicesController.Mouse.BlockMouse(false)

			deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
				ChatID: cd.ChatID,
				Text: i18n.Tf("Mouse_module.FreezeMouse_function.Error", map[string]string{
					"Error": err.Error(),
				}),
				ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
			})
			return
		}

		time.Sleep(time.Duration(durationSec) * time.Second)

		deps.DevicesController.Mouse.BlockMouse(false)

		deps.ControlChannel.EditMessage(msgID, controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Mouse_module.FreezeMouse_function.Unblocked"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}(seconds, msg.MessageID)

	return nil
}

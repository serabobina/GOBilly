package security

import (
	"Billy/agent/internal/MITRE/uninstaller"
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"Billy/domain/scripts"
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "security",
		Preview:     "Security_module.Preview",
		Description: "Security_module.Description",
	}
	selfDeleteFunc := &handler.DocFunction{
		Name:          "selfdelete",
		Preview:       "Security_module.SelfDelete_function.Preview",
		Documentation: "Security_module.SelfDelete_function.Documentation",
		Command:       "/selfdelete",
		Handler:       selfDelete_function_handler,
	}
	updateFunc := &handler.DocFunction{
		Name:          "update",
		Preview:       "Security_module.Update_function.Preview",
		Documentation: "Security_module.Update_function.Documentation",
		Command:       "/update",
		Handler:       update_function_handler,
	}
	m.AddDocFunction(selfDeleteFunc)
	m.AddDocFunction(updateFunc)
	return m
}

func selfDelete_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	m := controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   i18n.T("Security_module.SelfDelete_function.ByeBye"),
	}
	deps.ControlChannel.SendMessage(m)

	_ = deps.ControlChannel.Stop()

	deps.Close()

	err := uninstaller.New().Uninstall()

	go func() {
		time.Sleep(1 * time.Second)
		os.Exit(0)
	}()

	return err
}

func update_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	initMsgRes, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: cd.ChatID,
		Text:   i18n.T("Security_module.Update_function.SendFile"),
		ReplyMarkup: &controlChannel.ReplyMarkup{
			Buttons: []controlChannel.Button{
				utils.GetCancelFileCaptureButton(),
			}},
	})
	if err != nil {
		return err
	}

	h.Registry.StartFileCapture(cd.ChatID, cd.FromUser, func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, fd controlChannel.FileData) error {
		return updateWithFile(ctx, h, deps, fd, initMsgRes)
	}, true)

	return nil
}

func updateWithFile(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, fd controlChannel.FileData, initMsg controlChannel.MessageResult) error {
	_ = deps.ControlChannel.DeleteMessage(initMsg.MessageID, fd.ChatID)

	msg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: fd.ChatID,
		Text:   i18n.T("Security_module.Update_function.GettingFile"),
	})

	data, err := deps.ControlChannel.GetFileBytes(fd.FileID)
	deps.ControlChannel.DeleteMessage(msg.MessageID, fd.ChatID)
	if err != nil {
		return fmt.Errorf("%s", i18n.Tf("Security_module.Update_function.InvalidScriptError", map[string]string{
			"Error": err.Error(),
		}))
	}

	msg, err = deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: fd.ChatID,
		Text:   i18n.T("Security_module.Update_function.GotFile"),
	})

	contentString := string(data)

	script := strings.TrimSpace(contentString)

	cmd, err := scripts.GetUpdateCommandFromScript(script)
	deps.ControlChannel.DeleteMessage(msg.MessageID, fd.ChatID)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: fd.ChatID,
			Text: i18n.Tf("Security_module.Update_function.InvalidScriptError", map[string]string{
				"Error": err.Error(),
			}),
		})
	}

	res, err := deps.DevicesController.Shell.Execute(ctx, cmd, false, true)
	if err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      fd.ChatID,
			Text:        cmd,
			WithoutHTML: true,
		})
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: fd.ChatID,
			Text: i18n.Tf("Security_module.Update_function.ExecuteScriptError", map[string]string{
				"Error": fmt.Sprintf("%s: %s", err.Error(), res),
			}),
		})
	}

	platform := runtime.GOOS

	if err := deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: fd.ChatID,
		Text: i18n.Tf("Security_module.Update_function.Message", map[string]string{
			"Platform": platform,
		}),
	}); err != nil {
		return err
	}

	deps.Close()

	err = uninstaller.New().Uninstall()

	go func() {
		time.Sleep(2 * time.Second)
		os.Exit(0)
	}()

	return err
}

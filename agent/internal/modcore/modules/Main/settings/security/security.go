package security

import (
	"Billy/agent/internal/MITRE/uninstaller"
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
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

	deps.Close()

	err := uninstaller.New().Uninstall()

	go func() {
		time.Sleep(1 * time.Second)
		os.Exit(0)
	}()

	return err
}

func update_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	if strings.TrimSpace(cd.Args) == "" {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Security_module.Update_function.InvalidScriptError"),
		})
	}

	script := strings.TrimSpace(cd.Args)

	cmd, err := scripts.GetUpdateCommandFromScript(script)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Security_module.Update_function.InvalidScriptError"),
		})
	}

	res, err := deps.DevicesController.Shell.Execute(ctx, cmd)
	if err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        cmd,
			WithoutHTML: true,
		})
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Security_module.Update_function.ExecuteScriptError", map[string]string{
				"Error": fmt.Sprintf("%s: %s", err.Error(), res),
			}),
		})
	}

	platform := "linux"
	if runtime.GOOS == "windows" {
		platform = "windows"
	}

	if err := deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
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

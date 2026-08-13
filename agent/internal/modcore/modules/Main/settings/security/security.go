package security

import (
	"Billy/agent/internal/MITRE/uninstaller"
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/domain/controlChannel"
	"context"
	"os"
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
	m.AddDocFunction(selfDeleteFunc)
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

package handler

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler/auth"
	"Billy/domain/controlChannel"
	"context"
	"fmt"
	"sync"
)

type Handler struct {
	Registry *Registry
}

func NewHandler() *Handler {
	return &Handler{
		Registry: NewRegistry(),
	}
}

func (h *Handler) Run(deps *dependencies.Dependencies, ctx context.Context, callbackDataChan controlChannel.CallbackDataChan, commandDataChan controlChannel.CommandDataChan) error {
	const numWorkers = 5
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case cd, ok := <-callbackDataChan:
					if !ok {
						return
					}
					h.handleCallbackData(deps, cd)
				case cd, ok := <-commandDataChan:
					if !ok {
						return
					}
					h.handleCommandData(deps, cd)
				}
			}
		}()
	}

	wg.Wait()
	return nil
}

func (h *Handler) handleCallbackData(deps *dependencies.Dependencies, cd controlChannel.CallbackData) {
	defer func() {
		if r := recover(); r != nil {
			deps.ControlChannel.SendMessage(controlChannel.Message{
				ChatID: cd.ChatID,
				Text: i18n.Tf("Handler.Error", map[string]string{
					"Error": fmt.Sprintf("Critical Runtime Panic: %v", r),
				}),
			})
		}
	}()

	cb, exists := h.Registry.GetCallback(cd.Name)

	if !exists {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Handler.UnknownCallback", map[string]string{
				"Callback": cd.Name,
			}),
		})
		return
	}

	if err := auth.CheckAccess(deps.Settings, cd.FromUser, cd.Name); err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Handler.ActionIsNotAvailable"),
		})
		return
	}

	if err := cb.Handler(h, deps, cd); err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Handler.Error", map[string]string{
				"Error": err.Error(),
			}),
			WithoutHTML: true,
		})
	}
}

func (h *Handler) handleCommandData(deps *dependencies.Dependencies, cd controlChannel.CommandData) {
	defer func() {
		if r := recover(); r != nil {
			deps.ControlChannel.SendMessage(controlChannel.Message{
				ChatID: cd.ChatID,
				Text: i18n.Tf("Handler.Error", map[string]string{
					"Error": fmt.Sprintf("Critical Runtime Panic: %v", r),
				}),
			})
		}
	}()

	cmd, exists := h.Registry.GetCommand("/" + cd.Name)

	if !exists {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Handler.UnknownCommand", map[string]string{
				"Command": cd.Name,
			}),
		})
		return
	}

	if err := auth.CheckAccess(deps.Settings, cd.FromUser, cd.Name); err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Handler.ActionIsNotAvailable"),
		})
		return
	}

	if err := cmd.Handler(h, deps, cd); err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Handler.Error", map[string]string{
				"Error": err.Error(),
			}),
			WithoutHTML: true,
		})
	}
}

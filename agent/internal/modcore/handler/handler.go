package handler

import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler/auth"
	"Billy/domain/controlChannel"
	"context"
	"fmt"
	"sync"
)

type Handler struct {
	Registry *Registry
	mu       sync.RWMutex
}

func NewHandler() *Handler {
	return &Handler{
		Registry: NewRegistry(),
	}
}

func (h *Handler) Run(deps *dependies.Dependies, ctx context.Context, callbackDataChan controlChannel.CallbackDataChan, commandDataChan controlChannel.CommandDataChan) error {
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

func (h *Handler) handleCallbackData(deps *dependies.Dependies, cd controlChannel.CallbackData) {
	h.mu.RLock()
	cb, exists := h.Registry.callbacks[cd.Name]
	h.mu.RUnlock()

	if !exists {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   fmt.Sprintf(i18n.T("Handler.UnknownCallback"), cd.Name),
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
			Text:   fmt.Sprintf(i18n.T("Handler.Error"), err.Error()),
		})
	}

}

func (h *Handler) handleCommandData(deps *dependies.Dependies, cd controlChannel.CommandData) {
	h.mu.RLock()
	cmd, exists := h.Registry.commands["/"+cd.Name]
	h.mu.RUnlock()

	if !exists {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   fmt.Sprintf(i18n.T("Handler.UnknownCommand"), cd.Name),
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
			Text:   fmt.Sprintf(i18n.T("Handler.Error"), err.Error()),
		})
	}

}

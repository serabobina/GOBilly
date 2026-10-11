package handler

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler/auth"
	"Billy/domain/controlChannel"
	"context"
	"sync"
	"time"
)

type visitor struct {
	windowStart time.Time
	count       int
	warned      bool
}

type Handler struct {
	Registry *Registry
	visitors map[string]*visitor
	mu       sync.Mutex
}

func NewHandler() *Handler {
	return &Handler{
		Registry: NewRegistry(),
		visitors: make(map[string]*visitor),
	}
}

func (h *Handler) cleanupVisitors() {
	for {
		time.Sleep(3 * time.Minute)
		h.mu.Lock()
		for id, v := range h.visitors {
			if time.Since(v.windowStart) > 3*time.Minute {
				delete(h.visitors, id)
			}
		}
		h.mu.Unlock()
	}
}

func (h *Handler) checkRateLimit(userID string) (bool, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	v, exists := h.visitors[userID]
	if !exists {
		h.visitors[userID] = &visitor{windowStart: time.Now(), count: 1}
		return true, false
	}

	if time.Since(v.windowStart) > time.Minute {
		v.windowStart = time.Now()
		v.count = 1
		v.warned = false
		return true, false
	}

	v.count++

	if v.count > 20 {
		if !v.warned {
			v.warned = true
			return false, true
		}
		return false, false
	}

	return true, false
}

type task struct {
	isCallback bool
	isCommand  bool
	isFile     bool
	cb         controlChannel.CallbackData
	cmd        controlChannel.CommandData
	txt        controlChannel.TextData
	file       controlChannel.FileData
}

func (h *Handler) Run(deps *dependencies.Dependencies, ctx context.Context, callbackDataChan controlChannel.CallbackDataChan, commandDataChan controlChannel.CommandDataChan, textDataChan controlChannel.TextDataChan, fileDataChan controlChannel.FileDataChan) error {
	var wg sync.WaitGroup

	adminQueue := make(chan task, 100)
	userQueue := make(chan task, 100)

	mainUserID := deps.Settings.Get().General.MainUserID

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go h.worker(deps, ctx, &wg, userQueue)
	}

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go h.worker(deps, ctx, &wg, adminQueue)
	}

	processIncoming := func(fromUser, chatID string, qTask task) {
		if fromUser == mainUserID {
			adminQueue <- qTask
			return
		}

		allowed, warn := h.checkRateLimit(fromUser)
		if warn {
			deps.ControlChannel.SendMessage(controlChannel.Message{
				ChatID: chatID,
				Text:   i18n.T("Handler.AntiSpam.Message"),
			})
		}
		if allowed {
			userQueue <- qTask
		}
	}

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
				processIncoming(cd.FromUser, cd.ChatID, task{isCallback: true, cb: cd})

			case cd, ok := <-commandDataChan:
				if !ok {
					return
				}
				processIncoming(cd.FromUser, cd.ChatID, task{isCommand: true, cmd: cd})

			case td, ok := <-textDataChan:
				if !ok {
					return
				}
				processIncoming(td.FromUser, td.ChatID, task{txt: td})

			case fd, ok := <-fileDataChan:
				if !ok {
					return
				}
				processIncoming(fd.FromUser, fd.ChatID, task{isFile: true, file: fd})
			}
		}
	}()

	wg.Wait()
	return nil
}

func (h *Handler) worker(deps *dependencies.Dependencies, ctx context.Context, wg *sync.WaitGroup, queue <-chan task) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case t := <-queue:
			if t.isCallback {
				h.handleCallbackData(deps, t.cb)
			} else if t.isCommand {
				h.handleCommandData(deps, t.cmd)
			} else if t.isFile {
				h.handleFileData(deps, t.file)
			} else {
				h.handleTextData(deps, t.txt)
			}
		}
	}
}

func (h *Handler) handleCallbackData(deps *dependencies.Dependencies, cd controlChannel.CallbackData) {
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

	if err := SafeExecute(func(ctx context.Context) error { return cb.Handler(ctx, h, deps, cd) }); err != nil {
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
	if _, capturing := h.Registry.GetTextCapture(cd.ChatID); capturing {

		td := controlChannel.TextData{
			Text:      cd.Raw,
			ChatID:    cd.ChatID,
			MessageID: cd.MessageID,
			FromUser:  cd.FromUser,
		}

		h.handleTextData(deps, td)
		return
	}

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

	if err := SafeExecute(func(ctx context.Context) error { return cmd.Handler(ctx, h, deps, cd) }); err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Handler.Error", map[string]string{
				"Error": err.Error(),
			}),
			WithoutHTML: true,
		})
	}
}

func (h *Handler) handleTextData(deps *dependencies.Dependencies, td controlChannel.TextData) {
	captureHandler, exists := h.Registry.GetTextCapture(td.ChatID)
	if !exists {
		return
	}

	if td.Text == "exit" {
		h.Registry.StopTextCapture(td.ChatID)
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: td.ChatID,
			Text:   i18n.T("Handler.Capture.Exited"),
		})
		return
	}

	if err := SafeExecute(func(ctx context.Context) error { return captureHandler(ctx, h, deps, td) }); err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: td.ChatID,
			Text: i18n.Tf("Handler.Error", map[string]string{
				"Error": err.Error(),
			}),
			WithoutHTML: true,
		})
	}
}

func (h *Handler) handleFileData(deps *dependencies.Dependencies, fd controlChannel.FileData) {
	captureHandler, exists := h.Registry.GetFileCapture(fd.ChatID)
	if !exists {
		return
	}

	if err := SafeExecute(func(ctx context.Context) error { return captureHandler(ctx, h, deps, fd) }); err != nil {
		deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: fd.ChatID,
			Text: i18n.Tf("Handler.Error", map[string]string{
				"Error": err.Error(),
			}),
			WithoutHTML: true,
		})
	}
}

package utils

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/domain/controlChannel"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

const maxTelegramCallbackLength = 64

type Processing struct {
	deps     *dependencies.Dependencies
	msdID    string
	isActive bool
	chatID   string
}

func NewProcessing(deps *dependencies.Dependencies, chatID string) *Processing {
	return &Processing{
		deps:   deps,
		chatID: chatID,
	}
}

func (p *Processing) Send() error {
	p.Close()

	msg, err := p.deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: p.chatID,
		Text:   i18n.T("Common.Processing"),
	})
	if err != nil {
		return err
	}
	p.msdID = msg.MessageID
	p.isActive = true
	return nil
}

func (p *Processing) Close() error {
	if p.isActive {
		p.isActive = false
		return p.deps.ControlChannel.DeleteMessage(p.msdID, p.chatID)
	}
	return nil
}

func GetBackButton(backName string) controlChannel.Button {
	return controlChannel.Button{
		Name:    backName,
		Preview: i18n.T("Common.Back"),
	}
}

func GetDefaultKeyboard(backName string) *controlChannel.ReplyMarkup {
	markup := &controlChannel.ReplyMarkup{
		Buttons: []controlChannel.Button{},
	}

	if backName != "" {
		markup.Buttons = append(markup.Buttons, GetBackButton(backName))
	}

	return markup
}

func CreateCloseButton() controlChannel.Button {
	close_btn_name := "menu:close"

	return controlChannel.Button{
		Name:    close_btn_name,
		Preview: i18n.T("Common.Close"),
	}
}

func GetCloseKeyboard() *controlChannel.ReplyMarkup {
	markup := &controlChannel.ReplyMarkup{
		Buttons: []controlChannel.Button{
			CreateCloseButton(),
		},
	}

	return markup
}

func BuildHashedCallbackData(permission string, args ...any) string {
	var builder strings.Builder

	for i, arg := range args {
		if i > 0 {
			builder.WriteString(":")
		}
		builder.WriteString(fmt.Sprintf("%v", arg))
	}

	rawPayload := builder.String()

	hashBytes := sha256.Sum256([]byte(rawPayload))
	fullHash := hex.EncodeToString(hashBytes[:])

	prefix := permission + ":"
	availableHashLen := maxTelegramCallbackLength - len(prefix)

	if availableHashLen <= 0 {
		panic(fmt.Sprintf("permission '%s' is too long for telegram callback_data limit", permission))
	}

	trimmedHash := fullHash
	if len(trimmedHash) > availableHashLen {
		trimmedHash = trimmedHash[:availableHashLen]
	}

	return prefix + trimmedHash
}

func Install_ffmpeg(deps *dependencies.Dependencies, ChatID string) error {
	msg, err := deps.ControlChannel.SendMessageWithResult(controlChannel.Message{
		ChatID: ChatID,
		Text:   i18n.T("Devices_module.InstallFFmpeg_function.Started"),
	})
	if err != nil {
		return err
	}
	defer deps.ControlChannel.DeleteMessage(msg.MessageID, ChatID)

	if err := deps.DevicesController.Camera.InstallFFmpeg(); err != nil {
		return err
	}

	deps.ControlChannel.EditMessage(msg.MessageID, controlChannel.Message{
		ChatID: ChatID,
		Text:   i18n.T("Devices_module.InstallFFmpeg_function.Success"),
	})
	time.Sleep(1 * time.Second)
	return nil
}

func Start_capturing(h *handler.Handler, deps *dependencies.Dependencies, ChatID string, preview string, th handler.TextHandler) error {
	if _, exists := h.Registry.GetTextCapture(ChatID); exists {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: ChatID,
			Text:   i18n.T("Handler.CapturingHasAlreadyBeenStarted"),
		})
	}

	if err := deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: ChatID,
		Text: i18n.Tf("Handler.Capture.Started", map[string]string{
			"Preview": preview,
		}),
	}); err != nil {
		return err
	}

	h.Registry.StartTextCapture(ChatID, th)

	return nil
}

func BuildPagination(h *handler.Handler, deps *dependencies.Dependencies, allButtons []controlChannel.Button, limit int, page int, stateKey string, renderFunc func(page int) error) []controlChannel.Button {
	start := page * limit
	end := start + limit
	if end > len(allButtons) {
		end = len(allButtons)
	}

	if start >= len(allButtons) && len(allButtons) > 0 {
		return nil
	}

	var result []controlChannel.Button
	if len(allButtons) > 0 {
		result = append(result, allButtons[start:end]...)
	}

	var navButtons []controlChannel.Button
	if page > 0 {
		prevName := BuildHashedCallbackData("page_prev", stateKey, page-1)
		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name: prevName,
			Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, callbackData controlChannel.CallbackData) error {
				return renderFunc(page - 1)
			},
		}, handler.DefaultTTL)
		navButtons = append(navButtons, controlChannel.Button{Name: prevName, Preview: "⬅️"})
	}

	if end < len(allButtons) {
		nextName := BuildHashedCallbackData("page_next", stateKey, page+1)
		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name: nextName,
			Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, callbackData controlChannel.CallbackData) error {
				return renderFunc(page + 1)
			},
		}, handler.DefaultTTL)
		navButtons = append(navButtons, controlChannel.Button{Name: nextName, Preview: "➡️"})
	}

	result = append(result, navButtons...)
	return result
}

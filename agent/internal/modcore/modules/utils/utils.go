package utils

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/domain/controlChannel"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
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

package utils

import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/i18n"
	"Billy/domain/controlChannel"
)

type Processing struct {
	deps     *dependies.Dependies
	msdID    string
	isActive bool
	chatID   string
}

func NewProcesing(deps *dependies.Dependies, chatID string) *Processing {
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

func GetmenuButton() controlChannel.Button {
	return controlChannel.Button{
		Name:    "menu",
		Preview: i18n.T("Menu_module.Preview"),
	}
}

func GetDefaultKeyboard() *controlChannel.ReplyMarkup {
	return &controlChannel.ReplyMarkup{Buttons: []controlChannel.Button{GetmenuButton()}}
}

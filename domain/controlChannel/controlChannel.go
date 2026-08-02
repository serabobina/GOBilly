package controlChannel

import (
	"context"
	"errors"
)

type CallbackDataChan chan CallbackData
type CommandDataChan chan CommandData

type ReplyMarkup struct {
	Buttons []Button
}

type Button struct {
	Name    string
	Preview string
}

type Message struct {
	ChatID      string
	Text        string
	ReplyMarkup *ReplyMarkup
}

type MessageResult struct {
	MessageID string
}

type CallbackData struct {
	Name      string
	ChatID    string
	MessageID string
	FromUser  string
}

type CommandData struct {
	Name      string
	Args      string
	ChatID    string
	MessageID string
	FromUser  string
}

type ControlChannel interface {
	SendMessage(msg Message) error

	SendMessageWithResult(msg Message) (MessageResult, error)

	EditMessage(msgID string, msg Message) error

	DeleteMessage(msgID string, chatID string) error

	Run(ctx context.Context, callbackDataChan CallbackDataChan, commandDataChan CommandDataChan) error

	Stop() error
}

type ControlChannelFactory func(token string) ControlChannel

type ControlChannelInfo struct {
	Name        string
	Description string
	Factory     ControlChannelFactory
}

var AvailableControlChannels = []ControlChannelInfo{
	TelegramControlChannelInfo,
}

func GetInfoWithName(name string) (*ControlChannelInfo, error) {
	for _, s := range AvailableControlChannels {
		if s.Name == name {
			return &s, nil
		}
	}

	return nil, errors.New("Control channel name not found")
}

package controlChannel

import (
	"errors"
)

type ReplyMarkup struct {
	Buttons []Button
}

type Command struct {
	Command string
	Handler func(args []string, chatID string) error
}

type Button struct {
	Name    string
	Preview string
	Handler func(data CallbackData) error
}

type Message struct {
	ChatID      string
	Text        string
	ReplyMarkup *ReplyMarkup
}

type CallbackData struct {
	Name      string
	ChatID    string
	MessageID string
	FromUser  string
}

type ControlChannel interface {
	SendMessage(msg Message) error

	RegisterCommand(Command) error

	RegisterCallback(Button) error

	Run() error

	Stop() error

	IsRunning() bool
}

type ControlChannelFactory func(token string) ControlChannel

type ControlChannelInfo struct {
	Name        string
	Description string
	Factory     ControlChannelFactory
}

var AvailableControlChannels = []ControlChannelInfo{
	DebugControlChannelInfo,
}

func GetInfoWithName(name string) (*ControlChannelInfo, error) {
	for _, s := range AvailableControlChannels {
		if s.Name == name {
			return &s, nil
		}
	}

	return nil, errors.New("Control channel name not found")
}

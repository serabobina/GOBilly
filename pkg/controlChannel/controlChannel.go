package controlChannel

import (
	"errors"
)

type ReplyMarkup struct {
	Buttons []Button
}

type Command struct {
	Command string
	Handler CommandHandler
}

type Callback struct {
	Name    string
	Handler CallbackHandler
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

type CommandHandler func(cc ControlChannel, args []string, md MessageData) error
type CallbackHandler func(cc ControlChannel, cd CallbackData) error

type CallbackData struct {
	Name      string
	ChatID    string
	MessageID string
	FromUser  string
}

type MessageData struct {
	ChatID    string
	MessageID string
	FromUser  string
}

type ControlChannel interface {
	SendMessage(msg Message) error

	RegisterCommand(Command) error

	RegisterCallback(Callback) error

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

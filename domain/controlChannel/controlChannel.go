package controlChannel

import (
	"context"
	"errors"
)

type ControlChannelConfig struct {
	Token    string
	ProxyURL string // "http://ip:port" or "http://user:pass@ip:port"
}

type CallbackDataChan chan CallbackData
type CommandDataChan chan CommandData
type TextDataChan chan TextData

type ReplyMarkup struct {
	Buttons []Button
	Rows    [][]Button
}

type Button struct {
	Name    string
	Preview string
}

type Message struct {
	ChatID      string
	Text        string
	WithoutHTML bool
	ReplyMarkup *ReplyMarkup
}

type MessageResult struct {
	MessageID string
}

type TextData struct {
	Text      string
	ChatID    string
	MessageID string
	FromUser  string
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
	Raw       string
}

type MediaMessage struct {
	ChatID      string
	Caption     string
	FilePath    string
	FileBytes   []byte
	FileName    string
	ReplyMarkup *ReplyMarkup
}

type ControlChannel interface {
	SendMessage(msg Message) error
	SendMessageWithResult(msg Message) (MessageResult, error)
	EditMessage(msgID string, msg Message) error
	DeleteMessage(msgID string, chatID string) error
	SendDocument(msg MediaMessage) error
	SendVideo(msg MediaMessage) error
	SendAudio(msg MediaMessage) error
	SendPhoto(msg MediaMessage) error
	Run(ctx context.Context, callbackDataChan CallbackDataChan, commandDataChan CommandDataChan, textDataChan TextDataChan) error
	Stop() error
	GetPaginationLimit() int
	GetMaxFileSize() int64
}
type ControlChannelFactory func(cfg ControlChannelConfig) ControlChannel

type ControlChannelInfo struct {
	Name        string
	Description string
	Factory     ControlChannelFactory
}

var AvailableControlChannels = []ControlChannelInfo{
	TelegramControlChannelInfo,
	VKControlChannelInfo,
}

func GetInfoWithName(name string) (*ControlChannelInfo, error) {
	for _, s := range AvailableControlChannels {
		if s.Name == name {
			return &s, nil
		}
	}

	return nil, errors.New("Control channel name not found")
}

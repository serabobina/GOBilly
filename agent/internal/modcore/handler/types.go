package handler

import (
	"Billy/agent/internal/dependencies"
	"Billy/domain/controlChannel"
	"context"
	"time"
)

const DefaultTTL = 5 * time.Minute

type Command struct {
	Name    string
	Command string
	Handler CommandHandler
}

type Callback struct {
	Name    string
	Handler CallbackHandler
}

type CommandHandler func(ctx context.Context, h *Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData) error
type CallbackHandler func(ctx context.Context, h *Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error
type TextHandler func(ctx context.Context, h *Handler, deps *dependencies.Dependencies, td controlChannel.TextData) error
type FileHandler func(ctx context.Context, h *Handler, deps *dependencies.Dependencies, fd controlChannel.FileData) error

type InvokeData struct {
	IsCallback bool
	ChatID     string
	FromUser   string
	MessageID  string
}

func InvokeDataFromCallback(cd controlChannel.CallbackData) InvokeData {
	return InvokeData{
		ChatID:     cd.ChatID,
		FromUser:   cd.FromUser,
		IsCallback: true,
		MessageID:  cd.MessageID,
	}
}

func InvokeDataFromMessage(md controlChannel.CommandData) InvokeData {
	return InvokeData{
		ChatID:     md.ChatID,
		FromUser:   md.FromUser,
		IsCallback: false,
		MessageID:  md.MessageID,
	}
}

type Module struct {
	Name              string
	Preview           string
	Description       string
	Command           string
	Parent            *Module
	Modules           []*Module
	DocFunctions      []*DocFunction
	CallbackFunctions []*CallbackFunction
	BackName          string
}

func (m *Module) AddChildModule(child *Module) {
	child.Parent = m
	m.Modules = append(m.Modules, child)
}

func (m *Module) AddDocFunction(df *DocFunction) {
	df.Parent = m
	m.DocFunctions = append(m.DocFunctions, df)
}

func (m *Module) AddCallbackFunction(cf *CallbackFunction) {
	cf.Parent = m
	m.CallbackFunctions = append(m.CallbackFunctions, cf)
}

type DocFunction struct {
	Name          string
	Preview       string
	Documentation string
	Parent        *Module
	Command       string
	Handler       DocFunctionHandler
}

type DocFunctionHandler func(ctx context.Context, h *Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *DocFunction) error

type CallbackFunction struct {
	Name    string
	Preview string
	Handler CallbackFunctionHandler
	Parent  *Module
}

type CallbackFunctionHandler func(ctx context.Context, h *Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *CallbackFunction) error

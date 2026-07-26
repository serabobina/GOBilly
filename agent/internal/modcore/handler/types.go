package handler

import (
	"Billy/agent/internal/dependies"
	"Billy/pkg/controlChannel"
)

type Command struct {
	Name    string
	Command string
	Handler CommandHandler
}

type Callback struct {
	Name    string
	Handler CallbackHandler
}

type CommandHandler func(h *Handler, deps *dependies.Dependies, cd controlChannel.CommandData) error
type CallbackHandler func(h *Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error

type InvokeData struct {
	ChatID string
	UserID string
}

func InvokeDataFromCallback(cd controlChannel.CallbackData) InvokeData {
	return InvokeData{
		ChatID: cd.ChatID,
		UserID: cd.FromUser,
	}
}

func InvokeDataFromMessage(md controlChannel.CommandData) InvokeData {
	return InvokeData{
		ChatID: md.ChatID,
		UserID: md.FromUser,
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
	Handler       CommandHandler
}

type CallbackFunction struct {
	Name    string
	Preview string
	Handler CallbackHandler
	Parent  *Module
}

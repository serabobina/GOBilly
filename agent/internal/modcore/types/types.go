package types

import "Billy/pkg/controlChannel"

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

func InvokeDataFromMessage(md controlChannel.MessageData) InvokeData {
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

func (m *Module) Handle() {
	if m.Parent != nil {
		m.Parent.Modules = append(m.Parent.Modules, m)
	}
}

type DocFunction struct {
	Name          string
	Preview       string
	Documentation string
	Parent        *Module
	Command       string
	Handler       controlChannel.CommandHandler
}

func (d *DocFunction) Handle() {
	d.Parent.DocFunctions = append(d.Parent.DocFunctions, d)
}

type CallbackFunction struct {
	Name    string
	Preview string
	Handler controlChannel.CallbackHandler
	Parent  *Module
}

func (c *CallbackFunction) Handle() {
	c.Parent.CallbackFunctions = append(c.Parent.CallbackFunctions, c)
}

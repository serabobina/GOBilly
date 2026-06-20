package handler

import "Billy/agent/internal/controlChannel"

type Module struct {
	Name              string
	Preview           string
	Description       string
	Parent            *Module
	Modules           []*Module
	DocFunctions      []*DocFunction
	CallbackFunctions []*CallbackFunction
}

func (m *Module) Handle() {
	if m.Parent == nil {
		return
	}
	m.Parent.Modules = append(m.Parent.Modules, m)
}

type DocFunction struct {
	Name            string
	Preview         string
	Documentation   string
	Command         string
	CommandCallback func() error
	Parent          *Module
}

func (d *DocFunction) Handle() {
	d.Parent.DocFunctions = append(d.Parent.DocFunctions, d)
}

type CallbackFunction struct {
	Name     string
	Preview  string
	Callback func(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error
	Parent   *Module
}

func (c *CallbackFunction) Handle() {
	c.Parent.CallbackFunctions = append(c.Parent.CallbackFunctions, c)
}

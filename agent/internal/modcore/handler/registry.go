package handler

import (
	"Billy/agent/internal/dependies"
	"Billy/domain/controlChannel"
)

type Registry struct {
	callbacks  map[string]Callback
	commands   map[string]Command
	RootModule *Module
}

func NewRegistry() *Registry {
	return &Registry{
		callbacks: make(map[string]Callback),
		commands:  make(map[string]Command),
	}
}

func (r *Registry) RegisterModule(m *Module) {
	m.BackName = m.Name + ":back"

	r.RegisterCallback(Callback{
		Name: m.BackName,
		Handler: func(h *Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			i := InvokeDataFromCallback(cd)
			return ModuleHandler(h, deps, i, m)
		},
	})

	r.RegisterCallback(Callback{
		Name: m.Name,
		Handler: func(h *Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			i := InvokeDataFromCallback(cd)
			return ModuleHandler(h, deps, i, m)
		},
	})

	if m.Command != "" {
		ccd := Command{
			Name:    m.Name,
			Command: m.Command,
			Handler: func(h *Handler, deps *dependies.Dependies, cd controlChannel.CommandData) error {
				i := InvokeDataFromMessage(cd)
				return ModuleHandler(h, deps, i, m)
			},
		}
		r.RegisterCommand(ccd)
	}

	for _, cf := range m.CallbackFunctions {
		r.RegisterCallbackFunction(*cf)
	}

	for _, df := range m.DocFunctions {
		r.RegisterDocFunction(*df)
	}
}

func (r *Registry) RegisterDocFunction(df DocFunction) {
	c := Command{
		Name:    df.Name,
		Command: df.Command,
		Handler: df.Handler,
	}
	r.RegisterCommand(c)
	ck := Callback{
		Name: df.Name,
		Handler: func(h *Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			i := InvokeDataFromCallback(cd)
			return DocFunctionHandler(h, deps, i, &df)
		},
	}
	r.RegisterCallback(ck)
}

func (r *Registry) RegisterCallbackFunction(cf CallbackFunction) {
	c := Callback{
		Name:    cf.Name,
		Handler: cf.Handler,
	}
	r.RegisterCallback(c)
}

func (r *Registry) RegisterCommand(c Command) {
	key := c.Command
	if len(key) > 0 && key[0] != '/' {
		key = "/" + key
	}
	r.commands[key] = c

}

func (r *Registry) RegisterCallback(c Callback) {
	r.callbacks[c.Name] = c
}

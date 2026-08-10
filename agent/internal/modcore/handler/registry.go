package handler

import (
	"Billy/agent/internal/dependencies"
	"Billy/domain/controlChannel"
	"sync"
	"time"
)

type CallbackType int

const (
	Eternal CallbackType = iota
	Temporary
)

type CallbackEntry struct {
	Cb        Callback
	Type      CallbackType
	ExpiresAt time.Time
}

type Registry struct {
	mu         sync.RWMutex
	callbacks  map[string]CallbackEntry
	commands   map[string]Command
	RootModule *Module
}

func NewRegistry() *Registry {
	r := &Registry{
		callbacks: make(map[string]CallbackEntry),
		commands:  make(map[string]Command),
	}
	go r.startGC()
	return r
}

func (r *Registry) startGC() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		r.mu.Lock()
		now := time.Now()
		for name, entry := range r.callbacks {
			if entry.Type == Temporary && now.After(entry.ExpiresAt) {
				delete(r.callbacks, name)
			}
		}
		r.mu.Unlock()
	}
}

func (r *Registry) GetCallback(name string) (Callback, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entry, exists := r.callbacks[name]
	return entry.Cb, exists
}

func (r *Registry) GetCommand(name string) (Command, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cmd, exists := r.commands[name]
	return cmd, exists
}

func (r *Registry) RegisterCallback(c Callback) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.callbacks[c.Name] = CallbackEntry{
		Cb:   c,
		Type: Eternal,
	}
}

func (r *Registry) RegisterTemporaryCallback(c Callback, ttl time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.callbacks[c.Name] = CallbackEntry{
		Cb:        c,
		Type:      Temporary,
		ExpiresAt: time.Now().Add(ttl),
	}
}

func (r *Registry) RegisterCommand(c Command) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := c.Command
	if len(key) > 0 && key[0] != '/' {
		key = "/" + key
	}
	r.commands[key] = c
}

func (r *Registry) RegisterModule(m *Module) {
	m.BackName = m.Name + ":back"

	r.RegisterCallback(Callback{
		Name: m.BackName,
		Handler: func(h *Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			i := InvokeDataFromCallback(cd)
			return ModuleSample(h, deps, i, m)
		},
	})

	r.RegisterCallback(Callback{
		Name: m.Name,
		Handler: func(h *Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			i := InvokeDataFromCallback(cd)
			return ModuleSample(h, deps, i, m)
		},
	})

	if m.Command != "" {
		ccd := Command{
			Name:    m.Name,
			Command: m.Command,
			Handler: func(h *Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData) error {
				i := InvokeDataFromMessage(cd)
				return ModuleSample(h, deps, i, m)
			},
		}
		r.RegisterCommand(ccd)
	}

	for _, cf := range m.CallbackFunctions {
		r.RegisterCallbackFunction(cf)
	}

	for _, df := range m.DocFunctions {
		r.RegisterDocFunction(df)
	}
}

func (r *Registry) RegisterDocFunction(df *DocFunction) {
	c := Command{
		Name:    df.Name,
		Command: df.Command,
		Handler: func(h *Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData) error {
			return df.Handler(h, deps, cd, df)
		},
	}
	r.RegisterCommand(c)
	ck := Callback{
		Name: df.Name,
		Handler: func(h *Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			i := InvokeDataFromCallback(cd)
			return DocFunctionSample(h, deps, i, df)
		},
	}
	r.RegisterCallback(ck)
}

func (r *Registry) RegisterCallbackFunction(cf *CallbackFunction) {
	c := Callback{
		Name: cf.Name,
		Handler: func(h *Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return CallbackFunctionSample(h, deps, cd, cf)
		},
	}
	r.RegisterCallback(c)
}

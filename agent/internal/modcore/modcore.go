package modcore

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules"
	"Billy/domain/controlChannel"
	"context"

	"golang.org/x/sync/errgroup"
)

type ModCore struct {
	deps             *dependencies.Dependencies
	handler          *handler.Handler
	callbackDataChan controlChannel.CallbackDataChan
	commandDataChan  controlChannel.CommandDataChan
	textDataChan     controlChannel.TextDataChan
}

func New(deps *dependencies.Dependencies) *ModCore {
	h := handler.NewHandler()
	modules.Init(h)

	return &ModCore{
		deps:             deps,
		handler:          h,
		callbackDataChan: make(controlChannel.CallbackDataChan, 10),
		commandDataChan:  make(controlChannel.CommandDataChan, 10),
		textDataChan:     make(controlChannel.TextDataChan, 10),
	}
}

func (m *ModCore) Start(ctx context.Context) error {
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return m.handler.Run(m.deps, gCtx, m.callbackDataChan, m.commandDataChan, m.textDataChan)
	})

	g.Go(func() error {
		return m.deps.ControlChannel.Run(gCtx, m.callbackDataChan, m.commandDataChan, m.textDataChan)
	})

	if err := g.Wait(); err != nil {
		return err
	}

	return nil
}

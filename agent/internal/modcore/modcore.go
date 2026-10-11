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
	fileDataChan     controlChannel.FileDataChan
}

func New(deps *dependencies.Dependencies) *ModCore {
	h := handler.NewHandler()
	modules.Init(h)

	return &ModCore{
		deps:             deps,
		handler:          h,
		callbackDataChan: make(controlChannel.CallbackDataChan, 15),
		commandDataChan:  make(controlChannel.CommandDataChan, 15),
		textDataChan:     make(controlChannel.TextDataChan, 15),
		fileDataChan:     make(controlChannel.FileDataChan, 5),
	}
}

func (m *ModCore) Start(ctx context.Context) error {
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return m.handler.Run(m.deps, gCtx, m.callbackDataChan, m.commandDataChan, m.textDataChan, m.fileDataChan)
	})

	g.Go(func() error {
		return m.deps.ControlChannel.Run(gCtx, m.callbackDataChan, m.commandDataChan, m.textDataChan, m.fileDataChan)
	})

	if err := g.Wait(); err != nil {
		return err
	}

	return nil
}

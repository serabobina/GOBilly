package rat

import (
	"Billy/agent/internal/controlChannel"
	"Billy/agent/internal/modcore"
	"Billy/agent/internal/settings"
	"fmt"
)

func Run() error {
	if err := initializeModules(); err != nil {
		fmt.Printf("Failed to initialize modules: %v\n", err)
		return err
	}

	if err := runControlChannel(); err != nil {
		fmt.Printf("Control channel error: %v\n", err)
		return err
	}
	return nil
}

func runControlChannel() error {
	c, err := settings.Load()
	if err != nil {
		return err
	}

	channel := controlChannel.NewDebugControlChannel(c.ControlChannelToken)

	return channel.Run()
}

func initializeModules() error {
	modcore.RegisterModules()
	return nil
}

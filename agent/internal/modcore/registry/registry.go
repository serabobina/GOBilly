package registry

import (
	"Billy/agent/internal/logger"
	"Billy/agent/internal/modcore/auth"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/types"
	"Billy/pkg/controlChannel"
	"fmt"
	"math/rand"
	"time"
)

var (
	commandHandlers  = map[string]Command{}
	callbackHandlers = map[string]Callback{}
)

type Command struct {
	Name    string
	Command string
	Handler controlChannel.CommandHandler
}

type Callback struct {
	Name    string
	Handler controlChannel.CallbackHandler
}

func RegisterModule(m *types.Module) {

	rand.Seed(time.Now().UnixNano())
	m.BackName = "back_" + m.Name + "_" + fmt.Sprintf("%d", rand.Intn(99999999999))

	logger.Info(fmt.Sprintf("Registred backfunc callback: name: %s, module: %s", m.BackName, m.Name))

	RegisterCallback(Callback{
		Name: m.BackName,
		Handler: func(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error {
			i := types.InvokeDataFromCallback(cd)

			return handler.ModuleHandler(cc, i, m)
		},
	})

	RegisterCallback(Callback{
		Name: m.Name,
		Handler: func(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error {
			i := types.InvokeDataFromCallback(cd)
			return handler.ModuleHandler(cc, i, m)
		},
	})

	if m.Command != "" {
		cmd := Command{
			Name:    m.Name,
			Command: m.Command,
			Handler: func(cc controlChannel.ControlChannel, args []string, md controlChannel.MessageData) error {
				i := types.InvokeDataFromMessage(md)
				return handler.ModuleHandler(cc, i, m)
			},
		}
		RegisterCommand(cmd)
	}
}

func RegisterDocFunction(df types.DocFunction) {
	c := Command{
		Name:    df.Name,
		Command: df.Command,
		Handler: df.Handler,
	}
	RegisterCommand(c)
	ck := Callback{
		Name: df.Name,
		Handler: func(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error {
			i := types.InvokeDataFromCallback(cd)
			return handler.DocFunctionHandler(cc, i, &df)
		},
	}
	RegisterCallback(ck)
}

func RegisterCallbackFunction(cf types.CallbackFunction) {
	c := Callback{
		Name:    cf.Name,
		Handler: cf.Handler,
	}
	RegisterCallback(c)
}

func GetCommands() map[string]Command {
	return commandHandlers
}

func GetCallbacks() map[string]Callback {
	return callbackHandlers
}

func RegisterCommand(c Command) {
	c.Handler = command_handler_with_checking_access(c)
	commandHandlers[c.Name] = c
}

func RegisterCallback(c Callback) {
	c.Handler = callback_handler_with_checking_access(c)
	callbackHandlers[c.Name] = c
}

func callback_handler_with_checking_access(c Callback) controlChannel.CallbackHandler {
	return func(cc controlChannel.ControlChannel, cd controlChannel.CallbackData) error {
		if err := auth.CheckAccess(cd.FromUser, c.Name); err != nil {
			return err
		}
		return c.Handler(cc, cd)
	}
}

func command_handler_with_checking_access(c Command) controlChannel.CommandHandler {
	return func(cc controlChannel.ControlChannel, args []string, md controlChannel.MessageData) error {
		if err := auth.CheckAccess(md.FromUser, c.Name); err != nil {
			return err
		}
		return c.Handler(cc, args, md)
	}
}

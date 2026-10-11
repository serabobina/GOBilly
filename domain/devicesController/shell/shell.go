package shell

import "context"

type ShellController interface {
	Execute(ctx context.Context, command string, out bool, newProcess bool) (string, error)
}

func New() ShellController {
	return newShellController()
}

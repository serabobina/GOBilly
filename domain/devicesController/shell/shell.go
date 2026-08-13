package shell

import "context"

type ShellController interface {
	Execute(ctx context.Context, command string) (string, error)
}

func New() ShellController {
	return newShellController()
}

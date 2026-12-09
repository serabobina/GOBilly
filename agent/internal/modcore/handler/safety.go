package handler

import (
	"context"
	"fmt"
	"time"
)

const (
	HandlerTimeout = 6 * time.Minute

	FileTransferTimeout = 3 * time.Hour
)

func SafeExecute(executionFunc func(ctx context.Context) error) error {
	return SafeExecuteWithTimeout(executionFunc, HandlerTimeout)
}

func SafeExecuteLong(executionFunc func(ctx context.Context) error) error {
	return SafeExecuteWithTimeout(executionFunc, FileTransferTimeout)
}

func SafeExecuteWithTimeout(executionFunc func(ctx context.Context) error, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	errCh := make(chan error, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				errCh <- fmt.Errorf("critical runtime panic: %v", r)
			}
		}()

		errCh <- executionFunc(ctx)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		// Never block on errCh here: a handler stuck in code that ignores
		// ctx would pin this worker forever. The buffered channel lets the
		// goroutine above complete (or leak once, bounded) without a receiver.
		select {
		case err := <-errCh:
			// Both were ready: the handler already finished with this error.
			if err != nil {
				return err
			}
		default:
		}
		return fmt.Errorf("execution timed out after %v", timeout)
	}
}

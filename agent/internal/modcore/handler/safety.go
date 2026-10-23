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

	errCh := make(chan error, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				errCh <- fmt.Errorf("critical runtime panic: %v", r)
			}

			cancel()
		}()

		errCh <- executionFunc(ctx)
	}()

	select {
	case <-ctx.Done():

		err := <-errCh
		return fmt.Errorf("execution timed out after %v (last error: %v)", timeout, err)
	case err := <-errCh:
		cancel()
		return err
	}
}

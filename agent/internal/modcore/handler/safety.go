package handler

import (
	"context"
	"fmt"
	"time"
)

const HandlerTimeout = 6 * time.Minute

func SafeExecute(executionFunc func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), HandlerTimeout)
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
	case <-ctx.Done():
		return fmt.Errorf("execution timed out after %v", HandlerTimeout)
	case err := <-errCh:
		return err
	}
}

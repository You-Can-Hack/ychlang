package executor

import (
	"context"
	"fmt"
	"sync"
)

func (e *Executor) downloadPhase(parent context.Context, tasks []downloadTask) error {
	if len(tasks) == 0 {
		return nil
	}

	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	workers := e.opts.Workers
	if workers < 1 {
		workers = 1
	}
	if workers > len(tasks) {
		workers = len(tasks)
	}

	jobs := make(chan int)
	var wg sync.WaitGroup
	var once sync.Once
	var firstErr error

	worker := func() {
		defer wg.Done()

		for index := range jobs {
			if ctx.Err() != nil {
				continue
			}

			task := tasks[index]
			if err := task.action(ctx, task.request); err != nil {
				wrapped := fmt.Errorf(
					"%s.%s (línea %d, columna %d): %w",
					task.request.Service,
					task.request.Method,
					task.request.Line,
					task.request.Column,
					err,
				)
				once.Do(func() {
					firstErr = wrapped
					cancel()
				})
			}
		}
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker()
	}

sendLoop:
	for i := range tasks {
		select {
		case jobs <- i:
		case <-ctx.Done():
			break sendLoop
		}
	}
	close(jobs)
	wg.Wait()

	if firstErr != nil {
		return firstErr
	}
	if err := parent.Err(); err != nil {
		return err
	}
	return nil
}

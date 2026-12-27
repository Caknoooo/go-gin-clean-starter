package mailer

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

var (
	ErrQueueFull = errors.New("mail queue is full")
	ErrClosed    = errors.New("mailer is closed")
)

type AsyncOptions struct {
	Workers  int
	Capacity int
	Attempts int
	Backoff  time.Duration
}

func DefaultAsyncOptions() AsyncOptions {
	return AsyncOptions{Workers: 4, Capacity: 256, Attempts: 3, Backoff: time.Second}
}

type Async struct {
	sender  Sender
	logger  *slog.Logger
	options AsyncOptions
	queue   chan Message
	stop    context.Context
	abort   context.CancelFunc
	workers sync.WaitGroup
	mu      sync.RWMutex
	closed  bool
}

func NewAsync(sender Sender, logger *slog.Logger, options AsyncOptions) *Async {
	stop, abort := context.WithCancel(context.Background())
	async := &Async{
		sender:  sender,
		logger:  logger,
		options: options,
		queue:   make(chan Message, options.Capacity),
		stop:    stop,
		abort:   abort,
	}
	for range options.Workers {
		async.workers.Add(1)
		go async.work()
	}
	return async
}

func (a *Async) Send(_ context.Context, message Message) error {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.closed {
		return ErrClosed
	}
	select {
	case a.queue <- message:
		return nil
	default:
		return ErrQueueFull
	}
}

func (a *Async) Close(ctx context.Context) error {
	a.mu.Lock()
	if !a.closed {
		a.closed = true
		close(a.queue)
	}
	a.mu.Unlock()
	defer a.abort()

	drained := make(chan struct{})
	go func() {
		a.workers.Wait()
		close(drained)
	}()

	select {
	case <-drained:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (a *Async) work() {
	defer a.workers.Done()
	for message := range a.queue {
		if err := a.deliver(message); err != nil {
			a.logger.Error("mail not delivered", "subject", message.Subject, "error", err)
		}
	}
}

func (a *Async) deliver(message Message) error {
	var err error
	for attempt := range a.options.Attempts {
		if attempt > 0 {
			select {
			case <-time.After(a.options.Backoff << (attempt - 1)):
			case <-a.stop.Done():
				return errors.Join(err, a.stop.Err())
			}
		}
		if err = a.sender.Send(a.stop, message); err == nil {
			return nil
		}
	}
	return err
}

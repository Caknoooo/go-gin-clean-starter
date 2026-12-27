package mailer_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/mailer"
	"github.com/Caknoooo/go-gin-clean-starter/internal/testkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type senderFunc func() error

func (f senderFunc) Send(context.Context, mailer.Message) error {
	return f()
}

func TestAsyncRetriesAndDrainsOnClose(t *testing.T) {
	var calls atomic.Int32
	async := mailer.NewAsync(senderFunc(func() error {
		if calls.Add(1) == 1 {
			return errors.New("temporary")
		}
		return nil
	}), testkit.Logger(), mailer.AsyncOptions{Workers: 1, Capacity: 10, Attempts: 3, Backoff: time.Millisecond})

	for range 5 {
		require.NoError(t, async.Send(t.Context(), mailer.Message{}))
	}
	require.NoError(t, async.Close(t.Context()))
	assert.EqualValues(t, 6, calls.Load())
	assert.ErrorIs(t, async.Send(t.Context(), mailer.Message{}), mailer.ErrClosed)
}

func TestAsyncRejectsWhenFullAndCloseHonoursDeadline(t *testing.T) {
	release, started := make(chan struct{}), make(chan struct{})
	async := mailer.NewAsync(senderFunc(func() error {
		started <- struct{}{}
		<-release
		return nil
	}), testkit.Logger(), mailer.AsyncOptions{Workers: 1, Capacity: 1, Attempts: 1})

	require.NoError(t, async.Send(t.Context(), mailer.Message{}))
	<-started
	require.NoError(t, async.Send(t.Context(), mailer.Message{}))
	assert.ErrorIs(t, async.Send(t.Context(), mailer.Message{}), mailer.ErrQueueFull)

	deadline, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	assert.ErrorIs(t, async.Close(deadline), context.DeadlineExceeded)
	close(release)
	<-started
}

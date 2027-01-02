package event_test

import (
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/x/assert"
)

func TestResetWhileConsumerIsRunning(t *testing.T) {
	em := event.NewManager("reset-running", event.WithConsumerNum(1))

	started, release := make(chan struct{}), make(chan struct{})
	em.On("slow", event.ListenerFunc(func(event.Event) error {
		close(started)
		<-release
		return nil
	}))
	em.Async("slow", nil)
	<-started

	// Close() does not wait, so the consumer still handles the event here.
	assert.NoErr(t, em.Close())
	em.Reset()

	// Wait() is about the new lifecycle only, it must not wait for the old consumer.
	assert.NoErr(t, em.Wait())

	// the manager can be used again while the old consumer finishes
	called := 0
	em.On("new", event.ListenerFunc(func(event.Event) error { called++; return nil }))
	em.Async("new", nil)
	close(release)
	assert.NoErr(t, em.CloseWait())
	assert.Eq(t, 1, called)
}

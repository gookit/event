package event_test

import (
	"sync/atomic"
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/testutil/assert"
)

func TestManager_CloseTwice(t *testing.T) {
	newManager := func() (*event.Manager, *atomic.Int32) {
		var calls atomic.Int32
		em := event.NewManager("test")
		em.On("app.evt", event.ListenerFunc(func(e event.Event) error {
			calls.Add(1)
			return nil
		}))
		return em, &calls
	}

	t.Run("after async events", func(t *testing.T) {
		em, calls := newManager()
		em.Async("app.evt", nil)

		assert.NoError(t, em.CloseWait())
		assert.NoError(t, em.CloseWait())
		assert.NoError(t, em.Close())
		assert.Eq(t, int32(1), calls.Load())
	})

	t.Run("before the first async event", func(t *testing.T) {
		em, calls := newManager()
		assert.NoError(t, em.Close())

		em.Async("app.evt", nil)
		assert.NoError(t, em.CloseWait())
		assert.Eq(t, int32(1), calls.Load())
	})

	t.Run("after reset", func(t *testing.T) {
		em, calls := newManager()
		em.Async("app.evt", nil)
		assert.NoError(t, em.CloseWait())

		em.Reset()
		em.On("app.evt", event.ListenerFunc(func(e event.Event) error {
			calls.Add(1)
			return nil
		}))
		em.Async("app.evt", nil)
		assert.NoError(t, em.CloseWait())
		assert.NoError(t, em.CloseWait())
		assert.Eq(t, int32(2), calls.Load())
	})
}

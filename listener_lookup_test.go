package event_test

import (
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/x/assert"
)

func TestManager_ListenerNameLookup(t *testing.T) {
	for _, name := range []string{"**", " ** ", " job.started "} {
		t.Run(name, func(t *testing.T) {
			em := event.NewManager("lookup")
			calls := 0
			fn := event.ListenerFunc(func(event.Event) error {
				calls++
				return nil
			})
			em.On(name, fn)
			assert.True(t, em.HasListeners(name))
			assert.Eq(t, 1, em.ListenersCount(name))
			assert.NotNil(t, em.ListenersByName(name))

			em.RemoveListener(name, fn)
			em.MustFire("job.started", nil)
			assert.Eq(t, 0, calls)

			em.On(name, fn)
			em.RemoveListeners(name)
			em.MustFire("job.started", nil)
			assert.Eq(t, 0, calls)
		})
	}
}

func TestManager_WhitespaceDoesNotRemoveAll(t *testing.T) {
	em := event.NewManager("lookup")
	fn := event.ListenerFunc(func(event.Event) error { return nil })
	em.On("job.started", fn)
	em.RemoveListener(" ", fn)
	assert.True(t, em.HasListeners("job.started"))
	em.RemoveListener("", fn)
	assert.False(t, em.HasListeners("job.started"))
}

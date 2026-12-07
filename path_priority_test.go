package event_test

import (
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/x/assert"
)

// In ModePath one event can match several listener patterns. The matched
// listeners must still be called in priority order, not in the order the
// patterns happen to be read from the map.
func TestManager_FirePathMode_priorityAcrossPatterns(t *testing.T) {
	em := event.NewManager("path-priority", func(o *event.Options) {
		o.MatchMode = event.ModePath
	})

	var got []string
	em.On("app.**", event.ListenerFunc(func(event.Event) error {
		got = append(got, "low")
		return nil
	}), event.Low)
	em.On("app.db.*", event.ListenerFunc(func(event.Event) error {
		got = append(got, "high")
		return nil
	}), event.High)

	for i := 0; i < 100; i++ {
		got = nil
		em.MustFire("app.db.create", nil)
		assert.Eq(t, []string{"high", "low"}, got)
	}
}

// Listeners with the same priority keep a stable order too: the matched
// patterns are walked in name order.
func TestManager_FirePathMode_samePriorityIsStable(t *testing.T) {
	em := event.NewManager("path-order", func(o *event.Options) {
		o.MatchMode = event.ModePath
	})

	var got []string
	em.On("app.**", event.ListenerFunc(func(event.Event) error {
		got = append(got, "app.**")
		return nil
	}))
	em.On("app.db.*", event.ListenerFunc(func(event.Event) error {
		got = append(got, "app.db.*")
		return nil
	}))

	for i := 0; i < 100; i++ {
		got = nil
		em.MustFire("app.db.create", nil)
		assert.Eq(t, []string{"app.**", "app.db.*"}, got)
	}
}

// A listener that aborts the event still stops the listeners after it.
func TestManager_FirePathMode_abort(t *testing.T) {
	em := event.NewManager("path-abort", func(o *event.Options) {
		o.MatchMode = event.ModePath
	})

	var got []string
	em.On("app.**", event.ListenerFunc(func(e event.Event) error {
		got = append(got, "first")
		e.Abort(true)
		return nil
	}), event.High)
	em.On("app.db.*", event.ListenerFunc(func(event.Event) error {
		got = append(got, "second")
		return nil
	}), event.Low)

	em.MustFire("app.db.create", nil)
	assert.Eq(t, []string{"first"}, got)
}

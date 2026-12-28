package event_test

import (
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/x/assert"
)

// Once registers the listener under the normalized name (@@ -> *), so the callback
// must remove the same key. it used to remove the original name and kept firing.
func TestManager_Once_wildcardUnregisters(t *testing.T) {
	for _, name := range []string{"**", "*", " " + event.AllNode + " ", event.Wildcard} {
		em := event.NewManager("once-" + name)
		calls := 0
		em.Once(name, event.ListenerFunc(func(e event.Event) error {
			calls++
			return nil
		}))

		em.MustFire("job.started", nil)
		em.MustFire("job.finished", nil)
		assert.Eq(t, 1, calls, "name %q must run only once", name)
	}
}

// a name with surrounding whitespace is normalized on registration too
func TestManager_Once_namedWithSpaceUnregisters(t *testing.T) {
	em := event.NewManager("once-space")
	calls := 0
	em.Once(" evt ", event.ListenerFunc(func(e event.Event) error {
		calls++
		return nil
	}))

	em.MustFire("evt", nil)
	em.MustFire("evt", nil)
	assert.Eq(t, 1, calls)
}

// the package-level Once delegates to Manager.Once
func TestOnce_packageWrapper(t *testing.T) {
	calls := 0
	event.Once("**", event.ListenerFunc(func(e event.Event) error {
		calls++
		return nil
	}))

	event.MustFire("wrapped.started", nil)
	event.MustFire("wrapped.finished", nil)
	assert.Eq(t, 1, calls)
}

func TestManager_Once_nestedFire(t *testing.T) {
	for _, mode := range []uint8{event.ModeSimple, event.ModePath} {
		em := event.NewManager("nested")
		em.MatchMode = mode
		em.Once("evt", event.ListenerFunc(func(event.Event) error {
			em.MustFire("evt", event.M{"source": "inner"})
			return nil
		}), event.High)

		var calls []any
		em.Once("evt", event.ListenerFunc(func(e event.Event) error {
			calls = append(calls, e.Get("source"))
			return nil
		}))

		em.MustFire("evt", event.M{"source": "outer"})
		assert.Eq(t, []any{"inner"}, calls, "mode %d", mode)
	}
}

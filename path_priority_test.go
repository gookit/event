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

func TestManager_FirePathMode_literalAndWildcard(t *testing.T) {
	em := event.NewManager("shop", event.UsePathMode)
	var got []string
	for _, name := range []string{"order.paid", "order.created", "order.*", "**.paid"} {
		pattern := name
		em.On(pattern, event.ListenerFunc(func(event.Event) error {
			got = append(got, pattern)
			return nil
		}))
	}
	err, _ := em.Fire("order.paid", nil)
	assert.NoError(t, err)
	assert.Equal(t, []string{"**.paid", "order.*", "order.paid"}, got)
}

func TestManager_FirePathMode_slashInEventName(t *testing.T) {
	em := event.NewManager("shop", event.UsePathMode)
	called := false
	em.On("order.paid", event.ListenerFunc(func(event.Event) error {
		called = true
		return nil
	}))
	assert.NoError(t, em.FireEvent(event.New("order/paid", nil)))
	assert.True(t, called)
}

func TestManager_FirePathMode_mixedWildcards(t *testing.T) {
	for _, tt := range []struct {
		pattern string
		match   string
		miss    string
	}{
		{"app.*.**", "app.eu.create", "app.eu"},
		{"app.*.db.**", "app.eu.db.user.create", "app.eu.west.db.user.create"},
		{"**.db.*.create", "app.eu.db.user.create", "app.eu.db.user.role.create"},
	} {
		t.Run(tt.pattern, func(t *testing.T) {
			em := event.NewManager("mixed", event.UsePathMode)
			var got []string
			em.On(tt.pattern, event.ListenerFunc(func(e event.Event) error {
				got = append(got, e.Name())
				return nil
			}))

			em.MustFire(tt.match, nil)
			em.MustFire(tt.miss, nil)
			assert.Equal(t, []string{tt.match}, got)
		})
	}
}

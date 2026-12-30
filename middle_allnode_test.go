package event_test

import (
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/x/assert"
)

func TestManager_MiddleAllNodePattern(t *testing.T) {
	em := event.NewManager("test", event.UsePathMode)
	fn := event.ListenerFunc(func(event.Event) error { return nil })

	// "**" in the middle is documented as unsupported and such a
	// listener could never fire, so registering it must fail loudly.
	assert.Panics(t, func() {
		em.On("app.**.create", fn)
	})
	assert.False(t, em.HasListeners("app.**.create"))

	// Beginning and end positions keep working.
	assert.NotPanics(t, func() {
		em.On("app.**", fn)
		em.On("**.create", fn)
		em.On("app.*.**", fn)
	})
}

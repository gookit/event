package event_test

import (
	"testing"

	"github.com/gookit/event"
)

// TestAddEventRejectsWildcardNames pins the two name spaces: a listener name may be
// a pattern ("*", "**", "app.*"), but a pre-defined event name may not start with a
// wildcard, so AddEvent must reject "*" and "**".
func TestAddEventRejectsWildcardNames(t *testing.T) {
	for _, name := range []string{"*", "**"} {
		em := event.NewManager("wildcard-name")
		if err := em.AddEvent(event.New(name, nil)); err == nil {
			t.Errorf("AddEvent(%q) returned no error, want the name rejected: wildcards are listener patterns", name)
		}
	}

	em := event.NewManager("valid-name")
	if err := em.AddEvent(event.New("app.evt", nil)); err != nil {
		t.Errorf("AddEvent(%q) = %v, want no error", "app.evt", err)
	}
}

package event_test

import (
	"testing"
	"time"

	"github.com/gookit/event"
)

// TestAsyncDeliversWithZeroConsumerNum pins that a Manager built with
// ConsumerNum 0 substitutes the default number of consumers: a listened event
// fired asynchronously still reaches its listener.
func TestAsyncDeliversWithZeroConsumerNum(t *testing.T) {
	em := event.NewManager("zero-consumers", event.WithConsumerNum(0), event.WithChannelSize(0))
	defer func() { _ = em.CloseWait() }()

	delivered := make(chan string, 1)
	em.Listen("app.evt", event.ListenerFunc(func(e event.Event) error {
		delivered <- e.Name()
		return nil
	}))

	em.FireAsync(event.New("app.evt", event.M{"k": "v"}))

	select {
	case name := <-delivered:
		if name != "app.evt" {
			t.Fatalf("listener got event %q, want %q", name, "app.evt")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("event was not delivered with ConsumerNum 0: makeConsumers did not substitute the default")
	}
}

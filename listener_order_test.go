package event_test

import (
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/x/assert"
)

func TestManager_Fire_samePriorityKeepsAddOrder(t *testing.T) {
	em := event.NewManager("order")

	var got []int
	add := func(id int, priority int) {
		em.On("evt", event.ListenerFunc(func(event.Event) error {
			got = append(got, id)
			return nil
		}), priority)
	}

	// more than 12 items, so sort.Sort would not use the (stable) insertion sort
	want := []int{99}
	for i := 0; i < 30; i++ {
		add(i, event.Normal)
		want = append(want, i)
	}
	// a higher priority listener added last must run first, the others keep their order
	add(99, event.High)

	em.MustFire("evt", nil)
	assert.Eq(t, want, got)
}

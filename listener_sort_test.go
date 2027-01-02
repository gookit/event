package event_test

import (
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/x/assert"
)

// A listener that adds a listener with a higher priority and fires the same event
// again must not change the listeners the outer dispatch still has to call.
func TestManager_Fire_addListenerInNestedFire(t *testing.T) {
	for _, mode := range []uint8{event.ModeSimple, event.ModePath} {
		em := event.NewManager("test", func(o *event.Options) { o.MatchMode = mode })

		var calls []string
		record := func(name string) event.Listener {
			return event.ListenerFunc(func(e event.Event) error {
				calls = append(calls, name)
				return nil
			})
		}

		nested := false
		em.On("app.run", event.ListenerFunc(func(e event.Event) error {
			calls = append(calls, "first")
			if nested {
				return nil
			}

			nested = true
			em.On("app.run", record("high"), event.High)
			err, _ := em.Fire("app.run", nil)
			calls = append(calls, "|")
			return err
		}))
		em.On("app.run", record("second"))
		em.On("app.run", record("third"))

		err, _ := em.Fire("app.run", nil)
		assert.NoErr(t, err)
		assert.Eq(t, "first high first second third | second third", strings.Join(calls, " "))
	}
}

// The async consumers fire at the same time, so firing must not sort the queue.
func TestManager_Async_listenersSortedOnRegister(t *testing.T) {
	const listenerNum, eventNum = 20, 3

	for i := 0; i < 200; i++ {
		em := event.NewManager("test", event.WithConsumerNum(eventNum))

		var counts [listenerNum]int32
		for n := 0; n < listenerNum; n++ {
			count := &counts[n]
			em.On("app.run", event.ListenerFunc(func(e event.Event) error {
				atomic.AddInt32(count, 1)
				return nil
			}), n)
		}

		assert.Eq(t, listenerNum-1, em.ListenersByName("app.run").Items()[0].Priority)

		for n := 0; n < eventNum; n++ {
			em.Async("app.run", nil)
		}
		assert.NoErr(t, em.CloseWait())

		for n := range counts {
			assert.Eq(t, int32(eventNum), counts[n])
		}
	}
}

func TestListenerQueue_Sort_keepsRunningItems(t *testing.T) {
	low := &event.ListenerItem{Priority: event.Low}
	high := &event.ListenerItem{Priority: event.High}

	lq := (&event.ListenerQueue{}).Push(low).Push(high)
	items := lq.Items()

	assert.Eq(t, high, lq.Sort().Items()[0])
	assert.Eq(t, low, items[0])
	assert.Eq(t, high, items[1])
}

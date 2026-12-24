package event_test

import (
	"sync/atomic"
	"testing"

	"github.com/gookit/event"
	"github.com/gookit/goutil/testutil/assert"
)

func TestManager_FireC_consumerSurvivesListenerPanic(t *testing.T) {
	for name, enableLock := range map[string]bool{"no lock": false, "lock": true} {
		t.Run(name, func(t *testing.T) {
			em := event.NewManager("test", func(o *event.Options) {
				o.ConsumerNum = 1
				o.EnableLock = enableLock
			})

			var handled int32
			em.On("boom", event.ListenerFunc(func(e event.Event) error {
				panic("listener failed")
			}))
			em.On("ok", event.ListenerFunc(func(e event.Event) error {
				atomic.AddInt32(&handled, 1)
				return nil
			}))

			em.FireC("boom", nil)
			em.FireC("ok", nil)
			err := em.CloseWait()

			assert.Eq(t, int32(1), atomic.LoadInt32(&handled))
			assert.ErrMsg(t, err, "async consum event error: listener failed")
		})
	}
}

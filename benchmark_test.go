package event_test

import (
	"testing"

	"github.com/gookit/event"
)

func BenchmarkManager_Fire_no_listener(b *testing.B) {
	em := event.NewManager("test")
	em.On("app.up", event.ListenerFunc(func(e event.Event) error {
		return nil
	}))

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = em.Fire("app.up", nil)
	}
}

func BenchmarkManager_Fire_normal(b *testing.B) {
	em := event.NewManager("test")
	em.On("app.up", event.ListenerFunc(func(e event.Event) error {
		return nil
	}))

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = em.Fire("app.up", nil)
	}
}

func BenchmarkManager_Fire_wildcard(b *testing.B) {
	em := event.NewManager("test")
	em.On("app.*", event.ListenerFunc(func(e event.Event) error {
		return nil
	}))

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = em.Fire("app.up", nil)
	}
}

func BenchmarkManager_Fire_path(b *testing.B) {
	em := event.NewManager("shop", event.UsePathMode)
	listener := event.ListenerFunc(func(event.Event) error { return nil })
	for _, name := range []string{
		"order.created", "order.paid", "order.cancelled", "order.shipped",
		"user.created", "user.updated", "cart.updated", "payment.failed",
		"order.*", "*",
	} {
		em.On(name, listener)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = em.Fire("order.paid", nil)
	}
}

func BenchmarkManager_RemoveListenerMiss(b *testing.B) {
	em := event.NewManager("test")
	for _, name := range []string{"one", "two", "three", "four"} {
		for i := 0; i < 8; i++ {
			em.On(name, event.ListenerFunc(func(event.Event) error { return nil }))
		}
	}
	missing := event.ListenerFunc(func(event.Event) error { return nil })

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		em.RemoveListener("", missing)
	}
}

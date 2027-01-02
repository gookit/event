package event

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/gookit/goutil/x/basefn"
)

/*************************************************************
 * region Trigger event
 *************************************************************/

// MustTrigger alias of the method MustFire()
func (em *Manager) MustTrigger(name string, params M) Event { return em.MustFire(name, params) }

// MustFire fire event by name. will panic on error
func (em *Manager) MustFire(name string, params M) Event {
	err, e := em.Fire(name, params)
	if err != nil {
		panic(err)
	}
	return e
}

// Trigger alias of the method Fire()
func (em *Manager) Trigger(name string, params M) (error, Event) { return em.Fire(name, params) }

// Fire trigger event by name. if not found listener, will return (nil, nil)
func (em *Manager) Fire(name string, params M) (err error, e Event) {
	// call listeners handle event
	e, err = em.fireByName(name, params, false)
	return
}

// FireCtx fire event by name with context
func (em *Manager) FireCtx(ctx context.Context, name string, params M) (err error, e Event) {
	// call listeners handle event
	e, err = em.fireByNameCtx(ctx, name, params, false)
	return
}

// Async fire event by go channel.
//
// Note: if you want to use this method, you should
// call the method Close() after all events are fired.
func (em *Manager) Async(name string, params M) {
	_, _ = em.fireByName(name, params, true)
}

// FireC async fire event by go channel. alias of the method Async()
//
// Note: if you want to use this method, you should
// call the method Close() after all events are fired.
func (em *Manager) FireC(name string, params M) {
	_, _ = em.fireByName(name, params, true)
}

// fire event by name.
//
// if useCh is true, will async fire by channel. always return (nil, nil)
//
// On useCh=false:
//   - will call listeners handle event.
//   - if not found listener, will return (nil, nil)
func (em *Manager) fireByName(name string, params M, useCh bool) (Event, error) {
	//lint:ignore SA1012 nil context means "fire without context", it is checked in fireByNameCtx
	return em.fireByNameCtx(nil, name, params, useCh)
}

// fireByNameCtx fire event by name with context
func (em *Manager) fireByNameCtx(ctx context.Context, name string, params M, useCh bool) (e Event, err error) {
	name, err = goodNameOrErr(name, false)
	if err != nil {
		return nil, err
	}

	// use pre-defined Event
	if fc, ok := em.eventFc[name]; ok {
		e = fc() // make new instance
		if params != nil {
			e.SetData(params)
		}
	} else {
		// create new basic event instance
		e = em.newBasicEvent(name, params)
	}

	// warp context
	if ctx != nil {
		if ec, ok := e.(ContextAble); ok {
			ec.WithContext(ctx)
		} else {
			e = newContextEvent(ctx, e)
		}
	}

	// fire by channel
	if useCh {
		em.FireAsync(e)
		return nil, nil
	}

	// call listeners handle event
	err = em.fireEvent(e)
	return
}

// FireEvent fire event by given Event instance.
func (em *Manager) FireEvent(e Event) error { return em.fireEvent(e) }

// FireEventCtx fire event by given Event instance with context
func (em *Manager) FireEventCtx(ctx context.Context, e Event) (err error) {
	if ec, ok := e.(ContextAble); ok {
		ec.WithContext(ctx)
		return em.fireEvent(ec)
	}
	return em.fireEvent(newContextEvent(ctx, e))
}

// FireEventCtx fire event by given Event instance with context
func (em *Manager) fireEvent(e Event) (err error) {
	if em.EnableLock {
		em.Lock()
		defer em.Unlock()
	}

	// ensure aborted is false.
	e.Abort(false)
	name := e.Name()

	// get context
	var ctx context.Context
	if ec, ok := e.(ContextAble); ok {
		ctx = ec.Context()
	}

	// fire group listeners by wildcard. eg "db.user.*"
	if em.MatchMode == ModePath {
		err = em.firePathMode(ctx, name, e)
		return
	}

	// handle mode: ModeSimple
	err = em.fireSimpleMode(ctx, name, e)
	if err != nil || e.IsAborted() {
		return
	}

	// fire wildcard event listeners
	if lq, ok := em.listeners[Wildcard]; ok {
		for _, li := range lq.Sort().Items() {
			// Check context cancellation
			if ctx != nil {
				select {
				case <-ctx.Done():
					err = ctx.Err()
					return
				default:
				}
			}

			err = li.Listener.Handle(e)
			if err != nil || e.IsAborted() {
				break
			}
		}
	}
	return
}

// ModeSimple has group listeners by wildcard. eg "db.user.*"
//
// Example:
//   - event "db.user.add" will trigger listeners on the "db.user.*"
func (em *Manager) fireSimpleMode(ctx context.Context, name string, e Event) (err error) {
	// fire direct matched listeners. eg: db.user.add
	if lq, ok := em.listeners[name]; ok {
		// sort by priority before call.
		for _, li := range lq.Sort().Items() {
			// Check context cancellation
			if ctx != nil {
				select {
				case <-ctx.Done():
					err = ctx.Err()
					return
				default:
				}
			}

			err = li.Listener.Handle(e)
			if err != nil || e.IsAborted() {
				return
			}
		}
	}

	pos := strings.LastIndexByte(name, '.')

	// exists group
	if pos > 0 && pos < len(name) {
		groupName := name[:pos+1] + Wildcard // "app.*"

		if lq, ok := em.listeners[groupName]; ok {
			for _, li := range lq.Sort().Items() {
				// Check context cancellation
				if ctx != nil {
					select {
					case <-ctx.Done():
						err = ctx.Err()
						return
					default:
					}
				}

				err = li.Listener.Handle(e)
				if err != nil || e.IsAborted() {
					return
				}
			}
		}
	}

	return nil
}

// firePathMode fire group listeners by ModePath.
//
// Example:
//   - event "db.user.add" will trigger listeners on the "db.**"
//   - event "db.user.add" will trigger listeners on the "db.user.*"
func (em *Manager) firePathMode(ctx context.Context, name string, e Event) (err error) {
	patterns, mixed := em.matchedPathPatterns(name)
	if len(patterns) == 0 {
		return nil
	}

	// Every matched listener shares one priority: firing the patterns in name order
	// gives the order a stable priority sort would produce, so no listener slice has
	// to be built for them.
	if !mixed {
		for _, pattern := range patterns {
			lq := em.listeners[pattern]
			if lq == nil || lq.IsEmpty() {
				continue
			}

			if err = em.firePathListeners(ctx, e, lq.Sort().Items()); err != nil || e.IsAborted() {
				return err
			}
		}
		return nil
	}

	// Different priorities: the listeners of every matched pattern are sorted as a
	// whole, otherwise a High listener of one pattern could be called after a Low
	// listener of another.
	total := 0
	for _, pattern := range patterns {
		if lq := em.listeners[pattern]; lq != nil {
			total += lq.Len()
		}
	}

	// grow once: appending pattern by pattern reallocates the slice on every step
	items := make([]*ListenerItem, 0, total)
	for _, pattern := range patterns {
		lq := em.listeners[pattern]
		if lq == nil || lq.IsEmpty() {
			continue
		}
		items = append(items, lq.Sort().Items()...)
	}
	if len(items) == 0 {
		return nil
	}

	// sort by priority before call. listeners with the same priority keep the
	// pattern order, so the result does not depend on map iteration.
	if !sort.IsSorted(ByPriorityItems(items)) {
		sort.Stable(ByPriorityItems(items))
	}
	return em.firePathListeners(ctx, e, items)
}

// firePathListeners call the listeners in the given order.
func (em *Manager) firePathListeners(ctx context.Context, e Event, items []*ListenerItem) (err error) {
	for _, li := range items {
		// Check context cancellation
		if ctx != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
		}

		if err = li.Listener.Handle(e); err != nil || e.IsAborted() {
			return err
		}
	}
	return nil
}

// matchedPathPatterns collect the patterns matching name, in name order, and
// report whether their listeners hold more than one priority.
func (em *Manager) matchedPathPatterns(name string) (patterns []string, mixed bool) {
	patterns = make([]string, 0, len(em.listeners))

	first, hasFirst := 0, false
	for pattern, lq := range em.listeners {
		if pattern != name && !matchNodePath(pattern, name, ".") {
			continue
		}

		patterns = append(patterns, pattern)
		if lq == nil {
			continue
		}

		// walk the queue items: Sort() would be called again by the merge, and the
		// interface boxing of each call costs an allocation.
		for _, li := range lq.Items() {
			if !hasFirst {
				first, hasFirst = li.Priority, true
			} else if li.Priority != first {
				mixed = true
			}
		}
	}

	if len(patterns) > 1 {
		sort.Strings(patterns)
	}
	return
}

/*************************************************************
 * region Fire by channel
 *************************************************************/

// FireAsyncCtx async fire event by go channel, and with context TODO need?
// func (em *Manager) FireAsyncCtx(ctx context.Context, e Event)

// FireAsync async fire event by go channel.
//
// Note: if you want to use this method, you should
// call the method Close() after all events are fired.
//
// Example:
//
//	em := NewManager("test")
//	em.FireAsync("db.user.add", M{"id": 1001})
func (em *Manager) FireAsync(e Event) {
	// once make consumers
	em.oc.Do(func() {
		em.makeConsumers()
	})

	// dispatch event
	em.ch <- e
}

// async fire event by 'go' keywords
func (em *Manager) makeConsumers() {
	if em.ConsumerNum <= 0 {
		em.ConsumerNum = defaultConsumerNum
	}
	if em.ChannelSize <= 0 {
		em.ChannelSize = defaultChannelSize
	}

	// Reset() replaces em.ch and em.wg, so the consumers must not read them again.
	ch, wg := make(chan Event, em.ChannelSize), &sync.WaitGroup{}
	em.ch, em.wg = ch, wg

	// make event consumers
	for i := 0; i < em.ConsumerNum; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// keep running until channel closed
			for e := range ch {
				em.consumeEvent(e)
			}
		}()
	}
}

// consumeEvent fires one async event. A listener panic is recorded and does not stop the consumer.
func (em *Manager) consumeEvent(e Event) {
	defer func() {
		if err := recover(); err != nil {
			em.errMu.Lock()
			em.err = fmt.Errorf("async consum event error: %v", err)
			em.errMu.Unlock()
		}
	}()

	_ = em.FireEvent(e) // ignore async fire error
}

// FireBatch fire multi event at once.
//
// Usage:
//
//	FireBatch("name1", "name2", &MyEvent{})
func (em *Manager) FireBatch(es ...any) (ers []error) {
	for _, e := range es {
		var err error
		if name, ok := e.(string); ok {
			err, _ = em.Fire(name, nil)
		} else if evt, ok1 := e.(Event); ok1 {
			err = em.FireEvent(evt)
		} // ignore invalid param.

		if err != nil {
			ers = append(ers, err)
		}
	}
	return
}

// AsyncFire simple async fire event by 'go' keywords
func (em *Manager) AsyncFire(e Event) {
	go func(e Event) {
		_ = em.FireEvent(e)
	}(e)
}

// AwaitFire async fire event by 'go' keywords, but will wait return result
func (em *Manager) AwaitFire(e Event) (err error) {
	ch := make(chan error)

	go func(e Event) {
		err1 := em.FireEvent(e)
		ch <- err1
	}(e)

	err = <-ch
	close(ch)
	return
}

/*************************************************************
 * region Helper methods
 *************************************************************/

// MustCloseWait close channel and wait all async event done. panic if error
func (em *Manager) MustCloseWait() { basefn.PanicErr(em.CloseWait()) }

// CloseWait close channel and wait all async event done.
func (em *Manager) CloseWait() error {
	if err := em.Close(); err != nil {
		return err
	}
	return em.Wait()
}

// Wait wait all async event done.
func (em *Manager) Wait() error {
	if em.wg != nil {
		em.wg.Wait()
	}

	em.errMu.Lock()
	defer em.errMu.Unlock()
	return em.err
}

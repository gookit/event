package event

import (
	"reflect"
	"sort"
)

// There are some default priority constants
const (
	Min         = -300
	Low         = -200
	BelowNormal = -100
	Normal      = 0
	AboveNormal = 100
	High        = 200
	Max         = 300
)

/*************************************************************
 * region Listener
 *************************************************************/

// Listener interface
type Listener interface {
	Handle(e Event) error
}

// ListenerFunc func definition.
type ListenerFunc func(e Event) error

// Handle event. implements the Listener interface
func (fn ListenerFunc) Handle(e Event) error {
	return fn(e)
}

// Subscriber event subscriber interface.
//
// you can register multi event listeners in a struct func.
type Subscriber interface {
	// SubscribedEvents register event listeners
	//
	//  - key: is event name. eg "user.created" "user.*" "user.**"
	//  - value: can be Listener or ListenerItem interface
	SubscribedEvents() map[string]any
}

// ListenerItem storage a event listener and it's priority value.
type ListenerItem struct {
	Priority int
	Listener Listener
}

/*************************************************************
 * Listener Queue
 *************************************************************/

// ListenerQueue storage sorted Listener instance.
type ListenerQueue struct {
	items []*ListenerItem
}

// Len get items length
func (lq *ListenerQueue) Len() int {
	return len(lq.items)
}

// IsEmpty get items length == 0
func (lq *ListenerQueue) IsEmpty() bool {
	return len(lq.items) == 0
}

// Push get items length
func (lq *ListenerQueue) Push(li *ListenerItem) *ListenerQueue {
	lq.items = append(lq.items, li)
	return lq
}

// Sort the queue items by ListenerItem's priority.
//
// Priority:
//
//	High > Low
func (lq *ListenerQueue) Sort() *ListenerQueue {
	// if lq.IsEmpty() {
	// 	return lq
	// }
	ls := ByPriorityItems(lq.items)

	// check items is sorted. use a stable sort, so that listeners with the
	// same priority keep the order they were registered in.
	if !sort.IsSorted(ls) {
		// sort a copy: a running dispatch may still range over the current items.
		items := make([]*ListenerItem, len(ls))
		copy(items, ls)
		sort.Stable(ByPriorityItems(items))
		lq.items = items
	}

	return lq
}

// Items get all ListenerItem
func (lq *ListenerQueue) Items() []*ListenerItem {
	return lq.items
}

// Remove a listener from the queue
func (lq *ListenerQueue) Remove(listener Listener) {
	if listener == nil {
		return
	}

	// unsafe.Pointer(listener)
	ptrVal := getListenCompareKey(listener)

	for i, li := range lq.items {
		if getListenCompareKey(li.Listener) != ptrVal {
			continue
		}

		// Copy only on the first match. A running dispatch may still be
		// iterating over the original slice.
		newItems := make([]*ListenerItem, i, len(lq.items)-1)
		copy(newItems, lq.items[:i])
		for _, item := range lq.items[i+1:] {
			if getListenCompareKey(item.Listener) != ptrVal {
				newItems = append(newItems, item)
			}
		}
		if len(newItems) == 0 {
			newItems = nil
		}
		lq.items = newItems
		return
	}
}

// Clear all listeners
func (lq *ListenerQueue) Clear() {
	lq.items = lq.items[:0]
}

// getListenCompareKey get listener compare key
func getListenCompareKey(src Listener) reflect.Value {
	return reflect.ValueOf(src)
}

/*************************************************************
 * Sorted PriorityItems
 *************************************************************/

// ByPriorityItems type. implements the sort.Interface
type ByPriorityItems []*ListenerItem

// Len get items length
func (ls ByPriorityItems) Len() int {
	return len(ls)
}

// Less implements the sort.Interface.Less.
func (ls ByPriorityItems) Less(i, j int) bool {
	return ls[i].Priority > ls[j].Priority
}

// Swap implements the sort.Interface.Swap.
func (ls ByPriorityItems) Swap(i, j int) {
	ls[i], ls[j] = ls[j], ls[i]
}

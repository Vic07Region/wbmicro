package cache

import (
	"container/list"
	"sync"
	"time"
)

type entry[K comparable, V any] struct {
	key   K
	value V
	exp   time.Time
}

type LRUCache[K comparable, V any] struct {
	mu       sync.RWMutex
	ll       *list.List
	cache    map[K]*list.Element
	capacity int
	ttl      time.Duration
}

func NewLRUCache[K comparable, V any](capacity int, ttl time.Duration) *LRUCache[K, V] {
	return &LRUCache[K, V]{
		ll:       list.New(),
		cache:    make(map[K]*list.Element),
		capacity: capacity,
		ttl:      ttl,
	}
}

func (l *LRUCache[K, V]) Get(k K) (V, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var zero V
	if el, ok := l.cache[k]; ok {
		ent := el.Value.(entry[K, V])
		if l.ttl > 0 && time.Now().After(ent.exp) {
			l.ll.Remove(el)
			delete(l.cache, k)
			return zero, false
		}
		l.ll.MoveToFront(el)
		return ent.value, true
	}
	return zero, false
}

func (l *LRUCache[K, V]) Set(k K, v V) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if el, ok := l.cache[k]; ok {
		el.Value = entry[K, V]{key: k, value: v, exp: time.Now().Add(l.ttl)}
		l.ll.MoveToFront(el)
		return
	}
	el := l.ll.PushFront(entry[K, V]{key: k, value: v, exp: time.Now().Add(l.ttl)})
	l.cache[k] = el
	if l.ll.Len() > l.capacity {
		l.removeOldest()
	}
}

func (l *LRUCache[K, V]) removeOldest() {
	el := l.ll.Back()
	if el != nil {
		ent := el.Value.(entry[K, V])
		delete(l.cache, ent.key)
		l.ll.Remove(el)
	}
}

func (l *LRUCache[K, V]) WarmUp(kvs map[K]V) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, v := range kvs {
		el := l.ll.PushFront(entry[K, V]{key: k, value: v, exp: time.Now().Add(l.ttl)})
		l.cache[k] = el
		if l.ll.Len() > l.capacity {
			l.removeOldest()
		}
	}
}

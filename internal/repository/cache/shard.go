package cache

import (
	"container/list"
	"sync"
	"time"
)

type shard[K comparable, V any] struct {
	mu       sync.Mutex
	ll       *list.List
	cache    map[K]*list.Element
	capacity int
	ttl      time.Duration
}

func (s *shard[K, V]) get(k K) (V, bool) {
	var zero V
	s.mu.Lock()
	defer s.mu.Unlock()

	if el, ok := s.cache[k]; ok {
		ent := el.Value.(entry[K, V])
		// проверка ттл
		if s.ttl > 0 && time.Now().After(ent.exp) {
			// истекший
			s.ll.Remove(el)
			delete(s.cache, k)
			return zero, false
		}
		s.ll.MoveToFront(el)
		return ent.value, true
	}
	return zero, false
}

func (s *shard[K, V]) set(k K, v V) (bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	exp := time.Time{}
	if s.ttl > 0 {
		exp = time.Now().Add(s.ttl)
	}

	evicted := false
	if el, ok := s.cache[k]; ok {
		el.Value = entry[K, V]{key: k, value: v, exp: exp}
		s.ll.MoveToFront(el)
		return true, false
	}

	el := s.ll.PushFront(entry[K, V]{key: k, value: v, exp: exp})
	s.cache[k] = el

	if s.ll.Len() > s.capacity {
		back := s.ll.Back()
		if back != nil {
			ent := back.Value.(entry[K, V])
			delete(s.cache, ent.key)
			s.ll.Remove(back)
			evicted = true
		}
	}
	return false, evicted
}

func (s *shard[K, V]) delete(k K) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if el, ok := s.cache[k]; ok {
		s.ll.Remove(el)
		delete(s.cache, k)
		return true
	}
	return false
}

func (s *shard[K, V]) removeExpiredBack() int {
	if s.ttl <= 0 {
		return 0
	}
	removed := 0
	now := time.Now()
	for {
		back := s.ll.Back()
		if back == nil {
			break
		}
		ent := back.Value.(entry[K, V])
		if now.After(ent.exp) {
			delete(s.cache, ent.key)
			s.ll.Remove(back)
			removed++
			continue
		}
		break
	}
	return removed
}

func (s *shard[K, V]) trimToCapacity() int {
	removed := 0
	for s.ll.Len() > s.capacity {
		back := s.ll.Back()
		if back == nil {
			break
		}
		ent := back.Value.(entry[K, V])
		delete(s.cache, ent.key)
		s.ll.Remove(back)
		removed++
	}
	return removed
}

func (c *LRUCache[K, V]) getShard(k K) *shard[K, V] {
	idx := shardIndex(k, c.shardMask, c.shardCount)
	return c.shards[idx]
}

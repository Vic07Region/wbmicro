package cache

import (
	"sync/atomic"
	"time"
)

func (c *LRUCache[K, V]) cleanupWorker() {
	defer c.wg.Done()
	ticker := time.NewTicker(c.cleanupTick)
	defer ticker.Stop()

	currentShard := uint32(0)
	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			c.processSingleShard(&currentShard)
		}
	}
}

func (c *LRUCache[K, V]) processSingleShard(currentShard *uint32) {
	shard := c.getNextShard(currentShard)
	removed := c.cleanupShard(shard)
	c.updateTotalItems(removed)
}

func (c *LRUCache[K, V]) getNextShard(currentShard *uint32) *shard[K, V] {
	shard := c.shards[*currentShard]
	*currentShard = (*currentShard + 1) % c.shardCount
	return shard
}

func (c *LRUCache[K, V]) cleanupShard(s *shard[K, V]) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	removed := 0
	removed += c.cleanupExpiredEntries(s)
	removed += c.cleanupOverflow(s, 10-removed)
	return removed
}

func (c *LRUCache[K, V]) cleanupExpiredEntries(s *shard[K, V]) int {
	if s.ttl <= 0 {
		return 0
	}

	now := time.Now()
	removed := 0
	for removed < 10 {
		if !c.tryRemoveExpiredEntry(s, now) {
			break
		}
		removed++
	}
	return removed
}

func (c *LRUCache[K, V]) tryRemoveExpiredEntry(s *shard[K, V], now time.Time) bool {
	back := s.ll.Back()
	if back == nil {
		return false
	}

	ent := back.Value.(entry[K, V])
	if now.After(ent.exp) {
		delete(s.cache, ent.key)
		s.ll.Remove(back)
		return true
	}
	return false
}

func (c *LRUCache[K, V]) cleanupOverflow(s *shard[K, V], limit int) int {
	removed := 0
	for s.ll.Len() > s.capacity && removed < limit {
		if !c.tryRemoveOldestEntry(s) {
			break
		}
		removed++
	}
	return removed
}

func (c *LRUCache[K, V]) tryRemoveOldestEntry(s *shard[K, V]) bool {
	back := s.ll.Back()
	if back == nil {
		return false
	}

	ent := back.Value.(entry[K, V])
	delete(s.cache, ent.key)
	s.ll.Remove(back)
	return true
}

func (c *LRUCache[K, V]) updateTotalItems(removed int) {
	if removed > 0 {
		atomic.AddInt64(&c.totalItems, -int64(removed))
	}
}

package cache

import (
	"container/list"
	"sync"
	"sync/atomic"
	"time"
)

type entry[K comparable, V any] struct {
	key   K
	value V
	exp   time.Time
}

type LRUCache[K comparable, V any] struct {
	shards      []*shard[K, V]
	shardMask   uint32
	shardCount  uint32
	cleanupTick time.Duration
	stopCh      chan struct{}
	wg          sync.WaitGroup
	totalItems  int64
}

// capacity: суммарная желаемая вместимость по всем шартам.
// shardCount: количество шардов; рекомендуемое значение степень двойки (4,8,16,32,...).
// ttl: время жизни элемента (0 без TTL).
// cleanupTick: интервал фоновоой очистки (например 1s, 5s). Если 0, используется 1s.

func NewLRUCache[K comparable, V any](capacity int, shardCount int, ttl, cleanupTick time.Duration) *LRUCache[K, V] {
	if shardCount <= 0 {
		shardCount = 16
	}

	sc := nextPowerOfTwo(uint32(shardCount))
	if cleanupTick <= 0 {
		cleanupTick = time.Second
	}
	perShard := capacity / int(sc)
	if perShard <= 0 {
		perShard = 1
	}

	shards := make([]*shard[K, V], sc)
	for i := uint32(0); i < sc; i++ {
		shards[i] = &shard[K, V]{
			ll:       list.New(),
			cache:    make(map[K]*list.Element),
			capacity: perShard,
			ttl:      ttl,
		}
	}

	c := &LRUCache[K, V]{
		shards:      shards,
		shardMask:   sc - 1,
		shardCount:  sc,
		cleanupTick: cleanupTick,
		stopCh:      make(chan struct{}),
	}
	c.wg.Add(1)
	go c.cleanupWorker()

	return c
}

func (c *LRUCache[K, V]) Stop() {
	close(c.stopCh)
	c.wg.Wait()
}

func (c *LRUCache[K, V]) Get(k K) (V, bool) {
	s := c.getShard(k)
	return s.get(k)
}

func (c *LRUCache[K, V]) Set(k K, v V) {
	s := c.getShard(k)
	before, evicted := s.set(k, v)
	if !before {
		atomic.AddInt64(&c.totalItems, 1)
		if evicted {
			atomic.AddInt64(&c.totalItems, -1)
		}
	}
}

func (c *LRUCache[K, V]) Delete(k K) {
	s := c.getShard(k)
	removed := s.delete(k)
	if removed {
		atomic.AddInt64(&c.totalItems, -1)
	}
}

func (c *LRUCache[K, V]) Len() int64 {
	return atomic.LoadInt64(&c.totalItems)
}

func (c *LRUCache[K, V]) WarmUp(kvs map[K]V) {
	for k, v := range kvs {
		c.Set(k, v)
	}
}

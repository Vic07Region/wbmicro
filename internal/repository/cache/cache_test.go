package cache

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLRUCache_SetAndGet(t *testing.T) {
	c := NewLRUCache[string, int](2, 1, 0, 100*time.Millisecond)
	defer c.Stop()

	c.Set("a", 1)
	v, ok := c.Get("a")
	require.True(t, ok)
	require.Equal(t, 1, v)

	_, ok = c.Get("b")
	require.False(t, ok)
}

func TestLRUCache_UpdateValue(t *testing.T) {
	c := NewLRUCache[string, int](2, 1, 0, 100*time.Millisecond)
	defer c.Stop()

	c.Set("a", 1)
	c.Set("a", 2)

	v, ok := c.Get("a")
	require.True(t, ok)
	require.Equal(t, 2, v)
}

func TestLRUCache_Eviction(t *testing.T) {
	c := NewLRUCache[string, int](2, 1, 0, 100*time.Millisecond)
	defer c.Stop()

	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)

	// время на асинхронное вытеснение
	require.Eventually(t, func() bool {
		_, ok := c.Get("a")
		return !ok
	}, 200*time.Millisecond, 10*time.Millisecond)

	v, ok := c.Get("b")
	require.True(t, ok)
	require.Equal(t, 2, v)

	v, ok = c.Get("c")
	require.True(t, ok)
	require.Equal(t, 3, v)
}

func TestLRUCache_TTLExpiration(t *testing.T) {
	c := NewLRUCache[string, int](10, 1, 20*time.Millisecond, 10*time.Millisecond)
	defer c.Stop()

	c.Set("a", 1)

	// время на фоновую очистку
	require.Eventually(t, func() bool {
		_, ok := c.Get("a")
		return !ok
	}, 100*time.Millisecond, 5*time.Millisecond)
}

func TestLRUCache_WarmUp(t *testing.T) {
	c := NewLRUCache[string, int](2, 1, 0, 100*time.Millisecond)
	defer c.Stop()

	c.WarmUp(map[string]int{
		"a": 1,
		"b": 2,
	})

	v, ok := c.Get("a")
	require.True(t, ok)
	require.Equal(t, 1, v)

	v, ok = c.Get("b")
	require.True(t, ok)
	require.Equal(t, 2, v)
}

func TestLRUCache_OrderAfterGet(t *testing.T) {
	c := NewLRUCache[string, int](2, 1, 0, 100*time.Millisecond)
	defer c.Stop()

	c.Set("a", 1)
	c.Set("b", 2)

	_, ok := c.Get("a")
	require.True(t, ok)

	c.Set("c", 3)

	require.Eventually(t, func() bool {
		_, okB := c.Get("b")
		_, okA := c.Get("a")
		_, okC := c.Get("c")
		return !okB && okA && okC
	}, 200*time.Millisecond, 10*time.Millisecond)
}

func TestLRUCache_ShardedOperation(t *testing.T) {
	// тестим работу с несколькими шардами
	c := NewLRUCache[string, int](100, 4, 0, 100*time.Millisecond)
	defer c.Stop()

	// заполняем кэш значениями по разным шардам
	for i := 0; i < 50; i++ {
		c.Set(fmt.Sprintf("key-%d", i), i)
	}

	// проверяем что большинство элементов доступны
	var found int
	for i := 0; i < 50; i++ {
		if _, ok := c.Get(fmt.Sprintf("key-%d", i)); ok {
			found++
		}
	}
	require.GreaterOrEqual(t, found, 45) // позволяем небольшое вытеснение
}

func TestLRUCache_ConcurrentAccess(t *testing.T) {
	c := NewLRUCache[string, int](100, 4, 0, 100*time.Millisecond)
	defer c.Stop()

	var wg sync.WaitGroup
	const workers = 10
	const iterations = 1000

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				key := fmt.Sprintf("worker-%d-key-%d", id, j)
				c.Set(key, j)
				c.Get(key)
				if j%10 == 0 {
					c.Delete(key)
				}
			}
		}(i)
	}

	wg.Wait()
	maxExpected := int64(100 + c.shardCount)

	require.True(t, c.Len() > 0)
	// Даем время фоновому воркеру
	require.Eventually(t, func() bool {
		return c.Len() <= maxExpected
	}, 200*time.Millisecond, 10*time.Millisecond)
}

func TestLRUCache_CleanupWorkerStopsGracefully(t *testing.T) {
	c := NewLRUCache[string, int](10, 1, 100*time.Millisecond, 10*time.Millisecond)

	// время на запуск воркера
	time.Sleep(10 * time.Millisecond)

	// проверяем что горутина завершилась после остановки
	start := time.Now()
	c.Stop()
	elapsed := time.Since(start)

	// проверка на то что остановка произошла без зависаний
	require.Less(t, elapsed, 50*time.Millisecond)
}

func TestLRUCache_CapacityWithTTL(t *testing.T) {
	c := NewLRUCache[string, int](5, 1, 100*time.Millisecond, 10*time.Millisecond)
	defer c.Stop()

	// заполняем 5 элементов
	for i := 0; i < 5; i++ {
		c.Set(fmt.Sprintf("key-%d", i), i)
	}
	require.Equal(t, int64(5), c.Len())

	// Ждем истечения ттл
	time.Sleep(150 * time.Millisecond)

	// проверка что количество элементов уменьшилось
	require.Eventually(t, func() bool {
		return c.Len() < 5
	}, 200*time.Millisecond, 10*time.Millisecond)

	// новые элементы
	for i := 5; i < 10; i++ {
		c.Set(fmt.Sprintf("key-%d", i), i)
	}

	// проверка что кэш не превысил capacity
	require.Eventually(t, func() bool {
		return c.Len() <= 5
	}, 200*time.Millisecond, 10*time.Millisecond)
}

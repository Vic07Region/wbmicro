package cache

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLRUCache_SetAndGet(t *testing.T) {
	c := NewLRUCache[string, int](2, time.Minute)

	c.Set("a", 1)
	v, ok := c.Get("a")
	require.True(t, ok)
	require.Equal(t, 1, v)

	_, ok = c.Get("b")
	require.False(t, ok)
}

func TestLRUCache_UpdateValue(t *testing.T) {
	c := NewLRUCache[string, int](2, time.Minute)

	c.Set("a", 1)
	c.Set("a", 2)

	v, ok := c.Get("a")
	require.True(t, ok)
	require.Equal(t, 2, v)
}

func TestLRUCache_Eviction(t *testing.T) {
	c := NewLRUCache[string, int](2, time.Minute)

	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)

	_, ok := c.Get("a")
	require.False(t, ok)

	v, ok := c.Get("b")
	require.True(t, ok)
	require.Equal(t, 2, v)

	v, ok = c.Get("c")
	require.True(t, ok)
	require.Equal(t, 3, v)
}

func TestLRUCache_TTLExpiration(t *testing.T) {
	c := NewLRUCache[string, int](2, 10*time.Millisecond)

	c.Set("a", 1)
	time.Sleep(20 * time.Millisecond)

	_, ok := c.Get("a")
	require.False(t, ok)
}

func TestLRUCache_WarmUp(t *testing.T) {
	c := NewLRUCache[string, int](2, time.Minute)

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
	c := NewLRUCache[string, int](2, time.Minute)

	c.Set("a", 1)
	c.Set("b", 2)

	_, ok := c.Get("a")
	require.True(t, ok)

	c.Set("c", 3)

	_, ok = c.Get("b")
	require.False(t, ok)

	_, ok = c.Get("a")
	require.True(t, ok)

	_, ok = c.Get("c")
	require.True(t, ok)
}

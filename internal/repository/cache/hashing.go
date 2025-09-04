package cache

import (
	"fmt"
)

func fnv32StringFast(s string) uint32 {
	const (
		offset32 = 2166136261
		prime32  = 16777619
	)
	h := uint32(offset32)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= prime32
	}
	return h
}

func fnv32Uint(v uint32) uint32 {
	const (
		offset32 = 2166136261
		prime32  = 16777619
	)
	h := offset32 ^ (v & 0xFF)
	h ^= (v >> 8) & 0xFF
	h *= prime32
	h ^= (v >> 16) & 0xFF
	h *= prime32
	h ^= (v >> 24) & 0xFF
	h *= prime32
	return h
}

func shardIndex[K comparable](k K, shardMask uint32, shardCount uint32) uint32 {
	var h uint32
	switch key := any(k).(type) {
	case string:
		h = fnv32StringFast(key)
	case int:
		h = fnv32Uint(uint32(key))
	case int64:
		h = fnv32Uint(uint32(key) ^ uint32(key>>32))
	case uint64:
		h = fnv32Uint(uint32(key) ^ uint32(key>>32))
	case uint32:
		h = fnv32Uint(key)
	case uintptr:
		h = fnv32Uint(uint32(key))
	default:
		h = fnv32StringFast(fmt.Sprint(key))
	}

	if shardMask != 0 {
		return h & shardMask
	}
	return h % shardCount
}

func nextPowerOfTwo(v uint32) uint32 {
	if v == 0 {
		return 1
	}
	v--
	v |= v >> 1
	v |= v >> 2
	v |= v >> 4
	v |= v >> 8
	v |= v >> 16
	v++
	return v
}

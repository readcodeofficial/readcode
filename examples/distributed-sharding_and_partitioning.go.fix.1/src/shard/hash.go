package shard

import "hash/fnv"

// hashKey maps a partition key to a stable 32-bit value.
func hashKey(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32()
}

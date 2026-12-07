package vre

import (
	"golang.org/x/crypto/blake2b"
)

// Cache - HMAC-BLAKE2b cache key generation

// HmacCacheKey generates HMAC-BLAKE2b cache key from token sequence
func HmacCacheKey(tokens []uint32, secret []byte) string {
	// Serialize tokens as big-endian u32
	data := make([]byte, len(tokens)*4)
	for i, t := range tokens {
		data[i*4] = byte(t >> 24)
		data[i*4+1] = byte(t >> 16)
		data[i*4+2] = byte(t >> 8)
		data[i*4+3] = byte(t)
	}

	mac, _ := blake2b.New512(secret)
	mac.Write(data)
	return string(mac.Sum(nil))
}

// HmacCacheKeyFromString generates HMAC-BLAKE2b cache key from string
func HmacCacheKeyFromString(s string, secret []byte) string {
	mac, _ := blake2b.New512(secret)
	mac.Write([]byte(s))
	return string(mac.Sum(nil))
}
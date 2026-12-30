// Package dethash provides deterministic, zero-allocation non-cryptographic
// hash functions based on MurmurHash3-x64-128 with fixed seeds.
package dethash

import (
	"encoding/binary"
	"math/bits"
)

const (
	seed1 uint64 = 0x9e3779b97f4a7c15
	seed2 uint64 = 0xbf58476d1ce4e5b9

	c1 uint64 = 0x87c37b91114253d5
	c2 uint64 = 0x4cf5ad432745937f
)

// Sum128 returns the deterministic 128-bit MurmurHash3-x64-128 digest of data.
func Sum128(data []byte) (uint64, uint64) {
	h1, h2 := seed1, seed2
	n := len(data)
	nblocks := n / 16

	for i := range nblocks {
		off := i * 16
		k1 := binary.LittleEndian.Uint64(data[off : off+8])
		k2 := binary.LittleEndian.Uint64(data[off+8 : off+16])
		h1, h2 = mixBlock(h1, h2, k1, k2)
	}

	tail := data[nblocks*16:]
	var k1, k2 uint64
	for i := len(tail) - 1; i >= 0; i-- {
		if i >= 8 {
			k2 = (k2 << 8) | uint64(tail[i])
		} else {
			k1 = (k1 << 8) | uint64(tail[i])
		}
	}
	if len(tail) > 8 {
		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2
	}
	if len(tail) > 0 {
		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1
	}

	return finalize(h1, h2, uint64(n))
}

// Sum128String returns the deterministic 128-bit MurmurHash3-x64-128 digest of
// data without allocating or copying into a byte slice.
func Sum128String(data string) (uint64, uint64) {
	h1, h2 := seed1, seed2
	n := len(data)
	nblocks := n / 16

	for i := range nblocks {
		off := i * 16
		k1 := uint64(data[off]) |
			uint64(data[off+1])<<8 |
			uint64(data[off+2])<<16 |
			uint64(data[off+3])<<24 |
			uint64(data[off+4])<<32 |
			uint64(data[off+5])<<40 |
			uint64(data[off+6])<<48 |
			uint64(data[off+7])<<56
		k2 := uint64(data[off+8]) |
			uint64(data[off+9])<<8 |
			uint64(data[off+10])<<16 |
			uint64(data[off+11])<<24 |
			uint64(data[off+12])<<32 |
			uint64(data[off+13])<<40 |
			uint64(data[off+14])<<48 |
			uint64(data[off+15])<<56
		h1, h2 = mixBlock(h1, h2, k1, k2)
	}

	tail := data[nblocks*16:]
	var k1, k2 uint64
	for i := len(tail) - 1; i >= 0; i-- {
		if i >= 8 {
			k2 = (k2 << 8) | uint64(tail[i])
		} else {
			k1 = (k1 << 8) | uint64(tail[i])
		}
	}
	if len(tail) > 8 {
		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2
	}
	if len(tail) > 0 {
		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1
	}

	return finalize(h1, h2, uint64(n))
}

// Sum64 returns a deterministic 64-bit hash of data.
func Sum64(data []byte) uint64 {
	h1, _ := Sum128(data)
	return h1
}

// Sum64String returns a deterministic 64-bit hash of data without allocating.
func Sum64String(data string) uint64 {
	h1, _ := Sum128String(data)
	return h1
}

func mixBlock(h1, h2, k1, k2 uint64) (uint64, uint64) {
	k1 *= c1
	k1 = bits.RotateLeft64(k1, 31)
	k1 *= c2
	h1 ^= k1
	h1 = bits.RotateLeft64(h1, 27)
	h1 += h2
	h1 = h1*5 + 0x52dce729

	k2 *= c2
	k2 = bits.RotateLeft64(k2, 33)
	k2 *= c1
	h2 ^= k2
	h2 = bits.RotateLeft64(h2, 31)
	h2 += h1
	h2 = h2*5 + 0x38495ab5
	return h1, h2
}

func finalize(h1, h2, length uint64) (uint64, uint64) {
	h1 ^= length
	h2 ^= length
	h1 += h2
	h2 += h1
	h1 = fmix64(h1)
	h2 = fmix64(h2)
	h1 += h2
	h2 += h1
	return h1, h2
}

func fmix64(k uint64) uint64 {
	k ^= k >> 33
	k *= 0xff51afd7ed558ccd
	k ^= k >> 33
	k *= 0xc4ceb9fe1a85ec53
	k ^= k >> 33
	return k
}

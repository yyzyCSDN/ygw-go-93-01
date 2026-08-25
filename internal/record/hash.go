package record

import "github.com/cespare/xxhash/v2"

func hashLine(line string, seed uint64) uint64 {
	return xxhash.Sum64String(line) ^ seed
}

func HashBytes(data []byte) uint64 {
	return xxhash.Sum64(data)
}

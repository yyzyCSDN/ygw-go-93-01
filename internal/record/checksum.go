package record

import "fmt"

func VerifyChecksum(entries []Entry, seed uint64) uint64 {
	current := seed
	for _, entry := range entries {
		line := fmt.Sprintf("%04d\t%s\n", entry.Seq, entry.Text)
		current = hashLine(line, current)
	}
	return current
}

func EntryChecksum(entries []Entry) uint64 {
	return VerifyChecksum(entries, 0)
}

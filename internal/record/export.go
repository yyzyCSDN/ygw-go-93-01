package record

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Entry struct {
	Seq  int    `json:"seq"`
	Text string `json:"text"`
}

type Stats struct {
	Files    int    `json:"files"`
	Entries  int    `json:"entries"`
	Bytes    int64  `json:"bytes"`
	Checksum uint64 `json:"checksum"`
}

func (j *Journal) Stats() Stats {
	j.mu.Lock()
	defer j.mu.Unlock()
	files := 0
	if _, err := os.Stat(j.dir); err == nil {
		entries, _ := os.ReadDir(j.dir)
		files = len(entries)
	}
	return Stats{
		Files:    files,
		Entries:  j.seq,
		Bytes:    j.written,
		Checksum: j.checksum,
	}
}

func ReadEntries(dir string) ([]Entry, error) {
	files, err := filepath.Glob(filepath.Join(dir, "run-*.log"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []Entry
	for _, path := range files {
		handle, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		scanner := bufio.NewScanner(handle)
		for scanner.Scan() {
			line := scanner.Text()
			index := strings.IndexByte(line, '\t')
			if index <= 0 {
				handle.Close()
				return nil, fmt.Errorf("malformed journal line in %s", path)
			}
			var seq int
			if _, err := fmt.Sscanf(line[:index], "%d", &seq); err != nil {
				handle.Close()
				return nil, err
			}
			out = append(out, Entry{Seq: seq, Text: line[index+1:]})
		}
		if err := scanner.Err(); err != nil {
			handle.Close()
			return nil, err
		}
		if err := handle.Close(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

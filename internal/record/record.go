package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Journal struct {
	mu          sync.Mutex
	dir         string
	file        *os.File
	path        string
	written     int64
	maxBytes    int64
	openHandles int
	seq         int
	checksum    uint64
}

func NewJournal(dir string) (*Journal, error) {
	if dir == "" {
		return nil, fmt.Errorf("journal dir must not be empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create journal dir: %w", err)
	}
	j := &Journal{
		dir:      dir,
		maxBytes: 1 << 20,
	}
	if err := j.openNext(); err != nil {
		return nil, err
	}
	return j, nil
}

func (j *Journal) Append(entry string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return fmt.Errorf("journal is closed")
	}
	if j.written > 0 && j.written+int64(len(entry))+1 > j.maxBytes {
		if err := j.rotateLocked(); err != nil {
			return err
		}
	}
	line := fmt.Sprintf("%04d\t%s\n", j.seq, entry)
	j.seq++
	if _, err := j.file.WriteString(line); err != nil {
		return fmt.Errorf("write journal entry: %w", err)
	}
	j.written += int64(len(line))
	j.checksum = hashLine(line, j.checksum)
	return nil
}

func (j *Journal) OpenFiles() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.openHandles
}

func (j *Journal) Checksum() uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.checksum
}

func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.closeCurrent()
}

func (j *Journal) closeCurrent() error {
	if j.file == nil {
		return nil
	}
	if err := j.file.Sync(); err != nil {
		return fmt.Errorf("sync journal file on close: %w", err)
	}
	if err := j.file.Close(); err != nil {
		return fmt.Errorf("close journal file: %w", err)
	}
	j.file = nil
	j.path = ""
	j.written = 0
	j.openHandles--
	return nil
}

func (j *Journal) openNext() error {
	path := filepath.Join(j.dir, fmt.Sprintf("run-%04d.log", j.seq))
	handle, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open journal file: %w", err)
	}
	if err := handle.Sync(); err != nil {
		_ = handle.Close()
		return fmt.Errorf("sync journal file on open: %w", err)
	}
	j.file = handle
	j.path = path
	j.written = 0
	j.openHandles++
	return nil
}

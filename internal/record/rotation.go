package record

import "fmt"

func (j *Journal) Rotate() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.rotateLocked()
}

func (j *Journal) rotateLocked() error {
	if err := j.closeCurrent(); err != nil {
		return fmt.Errorf("close journal file on rotation: %w", err)
	}
	return j.openNext()
}

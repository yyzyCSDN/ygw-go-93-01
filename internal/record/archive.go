package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Archive struct {
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	Created time.Time `json:"created"`
}

func ArchiveDir(dir string, olderThan time.Duration) ([]Archive, error) {
	files, err := filepath.Glob(filepath.Join(dir, "run-*.log"))
	if err != nil {
		return nil, err
	}
	archiveDir := filepath.Join(dir, "archive")
	if err := os.MkdirAll(archiveDir, 0o755); err != nil {
		return nil, err
	}
	cutoff := time.Now().Add(-olderThan)
	var archived []Archive
	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if info.ModTime().After(cutoff) {
			continue
		}
		target := filepath.Join(archiveDir, fmt.Sprintf("%d-%s", info.ModTime().UnixNano(), filepath.Base(path)))
		if err := os.Rename(path, target); err != nil {
			return nil, err
		}
		archived = append(archived, Archive{
			Name:    filepath.Base(target),
			Size:    info.Size(),
			Created: info.ModTime(),
		})
	}
	sort.Slice(archived, func(i, j int) bool {
		return archived[i].Created.Before(archived[j].Created)
	})
	return archived, nil
}

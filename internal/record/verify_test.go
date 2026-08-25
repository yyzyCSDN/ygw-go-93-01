package record

import "testing"

func TestRunHandleClosed(t *testing.T) {
	j, err := NewJournal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append("one"); err != nil {
		t.Fatal(err)
	}
	if err := j.Rotate(); err != nil {
		t.Fatal(err)
	}
	if err := j.Append("two"); err != nil {
		t.Fatal(err)
	}
	if err := j.Rotate(); err != nil {
		t.Fatal(err)
	}
	if got := j.OpenFiles(); got != 1 {
		t.Fatalf("run record handle leak: %d open files, want 1", got)
	}
}

package rotate

import "fmt"

func NextSequence(current []string) []string {
	if len(current) < 2 {
		return append([]string(nil), current...)
	}
	next := append([]string(nil), current[1:]...)
	next = append(next, current[0])
	return next
}

func ValidateSequence(ids []string, allowed map[string]bool) error {
	if len(ids) == 0 {
		return fmt.Errorf("sequence must not be empty")
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !allowed[id] {
			return fmt.Errorf("pump %s is not part of the rotation group", id)
		}
		if seen[id] {
			return fmt.Errorf("pump %s appears more than once in sequence", id)
		}
		seen[id] = true
	}
	return nil
}

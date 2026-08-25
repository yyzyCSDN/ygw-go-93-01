package rotate

import (
	"sort"

	"waterbooster/internal/model"
)

type Wear struct {
	ID    string  `json:"id"`
	Hours float64 `json:"hours"`
}

func BalanceWear(pumps []model.PumpStatus, hours map[string]float64) []string {
	wear := make([]Wear, 0, len(pumps))
	for _, p := range pumps {
		wear = append(wear, Wear{ID: p.ID, Hours: hours[p.ID]})
	}
	sort.SliceStable(wear, func(i, j int) bool {
		return wear[i].Hours < wear[j].Hours
	})
	out := make([]string, 0, len(wear))
	for _, w := range wear {
		out = append(out, w.ID)
	}
	return out
}

func PrimaryOf(sequence []string) string {
	if len(sequence) == 0 {
		return ""
	}
	return sequence[0]
}

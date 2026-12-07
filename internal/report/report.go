// Package report renders classified changes for humans (text) or machines (JSON).
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"guardian/internal/diff"
	"guardian/internal/rules"
)

// Text prints breaking changes first, then safe ones, then a summary line.
func Text(w io.Writer, changes []diff.Change) {
	breaking, safe := rules.Count(changes)
	if len(changes) == 0 {
		fmt.Fprintln(w, "No API changes detected.")
		return
	}

	sorted := append([]diff.Change(nil), changes...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Severity > sorted[j].Severity // Breaking (1) before Safe (0)
	})

	for _, c := range sorted {
		label := "✅ SAFE    "
		if c.Severity == diff.Breaking {
			label = "❌ BREAKING"
		}
		fmt.Fprintf(w, "%s  %s %s\n   %s\n\n", label, c.Method, c.Path, c.Message)
	}

	exit := 0
	if breaking > 0 {
		exit = 1
	}
	fmt.Fprintf(w, "Result: %d breaking, %d safe  (exit code %d)\n", breaking, safe, exit)
}

// JSON prints a machine-readable report (useful for the future GitHub Action).
func JSON(w io.Writer, changes []diff.Change) error {
	breaking, safe := rules.Count(changes)
	if changes == nil {
		changes = []diff.Change{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{
		"changes": changes,
		"summary": map[string]int{"breaking": breaking, "safe": safe},
	})
}

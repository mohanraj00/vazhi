package core

import (
	"encoding/json"
	"fmt"
	"testing"
)

// BenchmarkRankChain measures the native package (R-4 to R-9), without a
// bridge or process start. The shapes and expected JSON value digests are
// from the independent #69 workload frozen at 27f58e59. The benchmark is
// intended to run on the released source before the #45 optimization.
func BenchmarkRankChain(b *testing.B) {
	cases := []struct {
		name, group, expected string
		length, extra         int
	}{
		{"any-1000", "any_of", "sha256:020a652824d3063f4d1865d17859947ac60e8241cd1b61df79c1f4368b6fba07", 1000, 0},
		{"all-1000", "all_of", "sha256:a5394507cc02cc8e6cd870503c1d1b2bb47633d7e123fdc3678f4131c2541bf4", 1000, 0},
		{"fan-1023", "any_of", "sha256:a13dcddeaee4945fcf69dba3c72fbef186a976d04104b6f41930b3df8637d8e7", 999, 24},
		{"refused-1001", "any_of", "sha256:734dbf1bba7b00d79291c15079eb05ca4ee3596610c23b2083a3a862e13b5603", 1001, 0},
	}
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			graph, table := benchmarkChain(b, c.length, c.extra, c.group)
			request := []byte(`{"state":{"met":[],"ruled_out":[]}}`)
			var result Result
			b.ReportAllocs()
			for b.Loop() {
				result = Rank(graph, table, request)
			}
			// Compare the JSON value, including the receipt, with the key from
			// the independent calculation. The key is over sorted JSON members.
			var value any
			if err := json.Unmarshal(result.JSON(), &value); err != nil {
				b.Fatal(err)
			}
			if actual := digest(benchmarkJSON(b, value)); actual != c.expected {
				b.Fatalf("result digest %s, want %s", actual, c.expected)
			}
		})
	}
}

func benchmarkJSON(b *testing.B, value any) []byte {
	b.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		b.Fatal(err)
	}
	return data
}

// Maps give the same stable member order as the frozen Python workload.
func benchmarkChain(b *testing.B, length, extra int, group string) ([]byte, []byte) {
	id := func(n int) string { return fmt.Sprintf("o-%04d", n) }
	outcomes := make([]map[string]any, 0, length+extra)
	steps := make([]map[string]string, 0, length+extra)
	probabilities := make([]map[string]string, 0, length+extra)
	success := make([]map[string]string, 0, length+extra)
	for n := 1; n <= length+extra; n++ {
		name := id(n)
		outcome := map[string]any{"id": name, "worth": "1"}
		if n > 1 {
			need := n - 1
			if n > length {
				need = length - 1
			}
			outcome["needs"] = []map[string][]string{{group: {id(need)}}}
		}
		outcomes = append(outcomes, outcome)
		steps = append(steps, map[string]string{"id": "s" + name, "meets": name, "cost": "0.1"})
		probabilities = append(probabilities, map[string]string{"id": name, "probability": "0.999999"})
		success = append(success, map[string]string{"id": "s" + name, "success": "0.9"})
	}
	return benchmarkJSON(b, map[string]any{"vazhi": "graph/1", "outcomes": outcomes, "steps": steps}),
		benchmarkJSON(b, map[string]any{"vazhi": "table/1", "outcomes": probabilities, "steps": success})
}

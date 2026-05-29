//ff:func feature=chain type=util control=sequence
//ff:what test: TestFilterByRate
package chain

import "testing"

func TestFilterByRate(t *testing.T) {
	results := []ChonResult{
		{Name: "A", Chon: 1}, // kept unconditionally
		{Name: "B", Chon: 2}, // score above rate → kept
		{Name: "C", Chon: 2}, // score below rate → removed
		{Name: "D", Chon: 3}, // no score → removed
	}
	scores := map[int]float64{
		1: 0.9,
		2: 0.1,
	}
	kept, keptScores, removed := FilterByRate(results, scores, 0.5)

	if len(kept) != 2 {
		t.Fatalf("kept = %v, want 2 items", kept)
	}
	if kept[0].Name != "A" || kept[1].Name != "B" {
		t.Errorf("kept names = %v, want [A B]", kept)
	}
	if removed != 2 {
		t.Errorf("removed = %d, want 2", removed)
	}
	// B was kept at index 1; its score recorded against kept position
	if keptScores[1] != 0.9 {
		t.Errorf("keptScores[1] = %v, want 0.9", keptScores[1])
	}
	// A (chon=1) has no recorded score
	if _, ok := keptScores[0]; ok {
		t.Errorf("keptScores[0] should be absent for chon=1 result")
	}
}

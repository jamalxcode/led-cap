package party

import "testing"

func TestEveryShowIsInOneGroup(t *testing.T) {
	seen := map[string]int{}
	for _, g := range Groups {
		if n := len(Pick(g.IDs, nil)); n != len(g.IDs) {
			t.Errorf("%s: %d of %d shows exist", g.Name, n, len(g.IDs))
		}
		for _, id := range g.IDs {
			seen[id]++
		}
	}
	for _, p := range Presets {
		if seen[p.ID] != 1 {
			t.Errorf("%s is in %d groups", p.ID, seen[p.ID])
		}
	}
	if len(Pick(Best, nil)) != 6 {
		t.Error("a best show is missing")
	}
	if l := Pick(Best, []string{"nytoast"}); l[0].ID != "nytoast" || len(l) != 6 {
		t.Error("favourites don't come first")
	}
}

func TestClipsMove(t *testing.T) {
	for _, p := range Presets {
		s, err := Build(p.ID, Params{W: 32, H: 16})
		if err != nil {
			t.Fatal(err)
		}
		c := s.Clip(32)
		moves := false
		for _, f := range c {
			if f.W != 32 || f.H != 16 {
				t.Fatalf("%s: frame is %d×%d", p.ID, f.W, f.H)
			}
			for i := range f.Px {
				moves = moves || f.Px[i] != c[0].Px[i]
			}
		}
		if !moves || len(c) > 40 {
			t.Errorf("%s: %d pictures, moves %v", p.ID, len(c), moves)
		}
	}
}

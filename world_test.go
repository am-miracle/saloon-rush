package rush

import "testing"

func load(t *testing.T, path string) *Problem {
	t.Helper()
	w, err := LoadWorld(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewProblem(w)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func loadTier1(t *testing.T) *Problem { return load(t, "world-tier-1.json") }
func loadTier2(t *testing.T) *Problem { return load(t, "world-tier-2.json") }

func TestParseTier1(t *testing.T) {
	p := loadTier1(t)
	w := p.World
	if w.Instance != "tier1-05" || w.ShiftEnd != 180 {
		t.Fatalf("instance %q shift_end %d", w.Instance, w.ShiftEnd)
	}
	if len(w.Nodes) != 40 || len(w.Edges) != 49 || len(w.Orders) != 20 || len(p.Drivers) != 1 {
		t.Fatalf("nodes %d edges %d orders %d drivers %d", len(w.Nodes), len(w.Edges), len(w.Orders), len(p.Drivers))
	}
	if d := p.Drivers[0]; d.ID != "speedster-1" || w.Nodes[d.Start].ID != "S0" || d.Class.Capacity != 4 {
		t.Fatalf("driver %+v", d)
	}
	if e := w.Edges[0]; e.A != "S0" || e.B != "F14" || e.Length != 3 || e.Congestion != 2.3 {
		t.Fatalf("first edge %+v", e)
	}
	o := w.Orders[19]
	if o.ID != "O-0020" || w.Nodes[p.Target[19]].ID != "T2" || w.Nodes[p.Fence[19]].ID != "F8" || o.ReadyAt != 108 || o.Deadline != 126 {
		t.Fatalf("last order %+v", o)
	}
}

func TestParseTier2(t *testing.T) {
	p := loadTier2(t)
	w := p.World
	if w.Instance != "tier2-01" || w.ShiftEnd != 240 {
		t.Fatalf("instance %q shift_end %d", w.Instance, w.ShiftEnd)
	}
	if len(w.Nodes) != 250 || len(w.Edges) != 325 || len(w.Orders) != 120 || len(p.Drivers) != 10 {
		t.Fatalf("nodes %d edges %d orders %d drivers %d", len(w.Nodes), len(w.Edges), len(w.Orders), len(p.Drivers))
	}
	caps := map[string]int{}
	for _, d := range p.Drivers {
		caps[d.ID] = d.Class.Capacity
	}
	if caps["speedster-1"] != 4 || caps["disguiser-1"] != 2 || caps["hauler-1"] != 8 {
		t.Fatalf("capacities %v", caps)
	}
}

func TestNewProblemRejects(t *testing.T) {
	cases := map[string]*World{
		"unknown target": {
			Nodes:   []Node{{ID: "S0"}},
			Drivers: []Driver{{ID: "d", Class: "speedster", Start: "S0"}},
			Orders:  []Order{{ID: "O1", Target: "T9", Fence: "S0"}},
		},
		"unknown class": {
			Nodes:   []Node{{ID: "S0"}},
			Drivers: []Driver{{ID: "d", Class: "wizard", Start: "S0"}},
		},
	}
	for name, w := range cases {
		if _, err := NewProblem(w); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

package rush

import "testing"

func TestEdgeCost(t *testing.T) {
	speedster, disguiser, hauler := Classes["speedster"], Classes["disguiser"], Classes["hauler"]
	cases := []struct {
		name   string
		edge   Edge
		class  Class
		want   int
		usable bool
	}{
		{"exact integer", Edge{Length: 2, Congestion: 1.0}, speedster, 1, true},
		{"half rounds up", Edge{Length: 3, Congestion: 1.0}, speedster, 2, true},
		{"congested", Edge{Length: 3, Congestion: 2.3}, speedster, 4, true},
		{"float noise", Edge{Length: 3, Congestion: 2.0}, speedster, 3, true},
		{"disguiser ignores congestion", Edge{Length: 3, Congestion: 2.5}, disguiser, 3, true},
		{"hauler speed 1.5", Edge{Length: 3, Congestion: 1.0}, hauler, 2, true},
		{"hauler congested", Edge{Length: 4, Congestion: 1.3}, hauler, 4, true},
		{"disguiser avoids exposed", Edge{Length: 1, Congestion: 1, Tags: []string{"exposed"}}, disguiser, 0, false},
		{"hauler avoids narrow", Edge{Length: 1, Congestion: 1, Tags: []string{"narrow"}}, hauler, 0, false},
		{"hauler may use exposed", Edge{Length: 3, Congestion: 1, Tags: []string{"exposed"}}, hauler, 2, true},
		{"speedster uses anything", Edge{Length: 2, Congestion: 1, Tags: []string{"narrow", "exposed"}}, speedster, 1, true},
	}
	for _, c := range cases {
		got, ok := EdgeCost(c.edge, c.class)
		if ok != c.usable || (ok && got != c.want) {
			t.Errorf("%s: got %d,%v want %d,%v", c.name, got, ok, c.want, c.usable)
		}
	}
}

func TestReferenceDistances(t *testing.T) {
	p := loadTier1(t)
	cases := []struct {
		from, to string
		want     int
	}{
		{"S0", "T1", 8},
		{"S0", "T3", 13},
		{"T1", "T2", 16},
		{"T3", "F9", 2},
		{"T2", "F10", 5},
	}
	dist := p.Drivers[0].Dist
	for _, c := range cases {
		if got := dist[p.Index[c.from]][p.Index[c.to]]; got != c.want {
			t.Errorf("%s->%s = %d, want %d", c.from, c.to, got, c.want)
		}
	}
}

func TestRestrictedClassDetours(t *testing.T) {
	w := &World{
		Nodes: []Node{{ID: "A"}, {ID: "B"}, {ID: "C"}},
		Edges: []Edge{
			{A: "A", B: "B", Length: 2, Congestion: 1, Tags: []string{"narrow"}},
			{A: "A", B: "C", Length: 3, Congestion: 1},
			{A: "C", B: "B", Length: 3, Congestion: 1},
		},
	}
	idx := map[string]int{"A": 0, "B": 1, "C": 2}
	if d := Distances(w, idx, Classes["speedster"]); d[0][1] != 1 {
		t.Errorf("speedster A->B = %d, want 1 (narrow shortcut)", d[0][1])
	}
	if d := Distances(w, idx, Classes["hauler"]); d[0][1] != 4 {
		t.Errorf("hauler A->B = %d, want 4 (detour via C)", d[0][1])
	}
}

func TestDistancesSymmetricAndConnected(t *testing.T) {
	for _, p := range []*Problem{loadTier1(t), loadTier2(t)} {
		for _, v := range p.Drivers {
			for i := range v.Dist {
				for j := range v.Dist {
					if v.Dist[i][j] == Unreachable {
						t.Fatalf("%s: %s unreachable from %s", v.ID, p.World.Nodes[j].ID, p.World.Nodes[i].ID)
					}
					if v.Dist[i][j] != v.Dist[j][i] {
						t.Fatalf("%s: asymmetric %d,%d", v.ID, i, j)
					}
				}
			}
		}
	}
}

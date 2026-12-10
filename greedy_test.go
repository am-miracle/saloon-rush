package rush

import "testing"

// checkSolution asserts the representation invariant: each order appears in exactly one route as
// one pickup before one drop, or is listed as unassigned, never both.
func checkSolution(t *testing.T, p *Problem, sol Solution) {
	t.Helper()
	if len(sol.Routes) != len(p.Drivers) {
		t.Fatalf("%d routes for %d drivers", len(sol.Routes), len(p.Drivers))
	}
	pickups := make([]int, len(p.Target))
	drops := make([]int, len(p.Target))
	for _, route := range sol.Routes {
		for _, s := range route {
			if s.Kind == Pickup {
				pickups[s.Order]++
			} else {
				if pickups[s.Order] == 0 {
					t.Fatalf("order %d dropped before pickup", s.Order)
				}
				drops[s.Order]++
			}
		}
	}
	unassigned := make([]int, len(p.Target))
	for _, o := range sol.Unassigned {
		unassigned[o]++
	}
	for o := range p.Target {
		in := pickups[o] == 1 && drops[o] == 1 && unassigned[o] == 0
		out := pickups[o] == 0 && drops[o] == 0 && unassigned[o] == 1
		if !in && !out {
			t.Fatalf("order %d: %d pickups, %d drops, unassigned %d times", o, pickups[o], drops[o], unassigned[o])
		}
	}
}

func TestGreedyIsValid(t *testing.T) {
	for _, p := range []*Problem{loadTier1(t), loadTier2(t)} {
		sol := p.Greedy()
		checkSolution(t, p, sol)
		r := p.Evaluate(sol)
		if !r.Valid {
			t.Fatalf("%s greedy invalid: %+v", p.World.Instance, r)
		}
		t.Logf("%s greedy: %d points, %d travel min, %d/%d orders", p.World.Instance, r.Score, r.Travel, len(p.Target)-len(sol.Unassigned), len(p.Target))
	}
}

func TestGreedyDropsUndeliverableOrders(t *testing.T) {
	p := sampleProblem(t, 7, Order{ID: "o", Target: "T1", Fence: "F1"})
	sol := p.Greedy()
	if len(sol.Routes[0]) != 0 || len(sol.Unassigned) != 1 {
		t.Fatalf("got %+v", sol)
	}
}

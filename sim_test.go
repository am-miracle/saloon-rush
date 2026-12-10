package rush

import "testing"

// sampleProblem is the example world from the challenge page: S0 -5min- T1 -5min- F1.
func sampleProblem(t *testing.T, shiftEnd int, orders ...Order) *Problem {
	t.Helper()
	w := &World{
		Instance: "tier1-sample",
		ShiftEnd: shiftEnd,
		Nodes:    []Node{{ID: "S0"}, {ID: "T1"}, {ID: "F1"}},
		Edges: []Edge{
			{A: "S0", B: "T1", Length: 10, Congestion: 1},
			{A: "T1", B: "F1", Length: 10, Congestion: 1},
		},
		Drivers: []Driver{{ID: "speedster-1", Class: "speedster", Start: "S0"}},
		Orders:  orders,
	}
	p, err := NewProblem(w)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func pair(o int) []Stop { return []Stop{{o, Pickup}, {o, Drop}} }

func TestSimulateWaitsForReadyAt(t *testing.T) {
	p := loadTier1(t)
	r := p.Simulate(0, pair(5)) // O-0006: T3 -> F9, ready 34, deadline 41
	if !r.Valid || r.Score != 100 || r.Travel != 15 {
		t.Fatalf("got %+v", r)
	}
	if r.Arrive[0] != 13 || r.Action[0] != 34 || r.Arrive[1] != 36 || r.Action[1] != 36 {
		t.Fatalf("times arrive %v action %v", r.Arrive, r.Action)
	}
}

func TestSimulateLatePenaltyAndFloor(t *testing.T) {
	p := sampleProblem(t, 120,
		Order{ID: "late", Target: "T1", Fence: "F1", ReadyAt: 0, Deadline: 7},
		Order{ID: "floor", Target: "T1", Fence: "F1", ReadyAt: 0, Deadline: 0},
	)
	if r := p.Simulate(0, pair(0)); r.Score != 85 {
		t.Fatalf("3 min late: got %d want 85", r.Score)
	}
	if r := p.Simulate(0, pair(1)); r.Score != 50 {
		t.Fatalf("10 min late: got %d want 50", r.Score)
	}
	floor := sampleProblem(t, 120, Order{ID: "o", Target: "T1", Fence: "F1", ReadyAt: 100, Deadline: 0})
	if r := floor.Simulate(0, pair(0)); r.Score != 20 {
		t.Fatalf("very late: got %d want 20", r.Score)
	}
}

func TestSimulateInvalid(t *testing.T) {
	p := loadTier1(t)
	fiveAtT1 := []Stop{{1, Pickup}, {7, Pickup}, {8, Pickup}, {10, Pickup}, {11, Pickup}}
	cases := map[string][]Stop{
		"drop before pickup": {{0, Drop}, {0, Pickup}},
		"over capacity":      fiveAtT1,
		"picked twice":       {{0, Pickup}, {0, Drop}, {0, Pickup}, {0, Drop}},
		"never dropped":      {{0, Pickup}},
	}
	for name, stops := range cases {
		if r := p.Simulate(0, stops); r.Valid || r.Score != InvalidScore {
			t.Errorf("%s: got %+v", name, r)
		}
	}
	short := sampleProblem(t, 9, Order{ID: "o", Target: "T1", Fence: "F1"})
	if r := short.Simulate(0, pair(0)); r.Valid {
		t.Errorf("past shift_end: got %+v", r)
	}
}

func TestSimulateEmptyIsValid(t *testing.T) {
	if r := loadTier1(t).Simulate(0, nil); !r.Valid || r.Score != 0 || r.Travel != 0 {
		t.Fatalf("got %+v", r)
	}
}

func TestSimulateUsesDriverClass(t *testing.T) {
	p := sampleProblem(t, 120,
		Order{ID: "a", Target: "T1", Fence: "F1"},
		Order{ID: "b", Target: "T1", Fence: "F1"},
		Order{ID: "c", Target: "T1", Fence: "F1"},
	)
	p.World.Drivers = append(p.World.Drivers, Driver{ID: "disguiser-1", Class: "disguiser", Start: "S0"})
	p.World.Edges[0].Congestion = 2
	p, err := NewProblem(p.World)
	if err != nil {
		t.Fatal(err)
	}
	three := []Stop{{0, Pickup}, {1, Pickup}, {2, Pickup}, {0, Drop}, {1, Drop}, {2, Drop}}
	if r := p.Simulate(0, three); !r.Valid || r.Travel != 15 {
		t.Fatalf("speedster: got %+v", r)
	}
	if r := p.Simulate(1, three); r.Valid {
		t.Fatalf("disguiser carries only 2: got %+v", r)
	}
	if r := p.Simulate(1, pair(0)); !r.Valid || r.Travel != 20 {
		t.Fatalf("disguiser at speed 1 ignoring congestion: got %+v", r)
	}
}

func TestEvaluateSumsRoutes(t *testing.T) {
	p := loadTier2(t)
	sol := p.EmptySolution()
	sol.Routes[0] = pair(0)
	sol.Routes[9] = pair(1)
	a, b := p.Simulate(0, pair(0)), p.Simulate(9, pair(1))
	if r := p.Evaluate(sol); !r.Valid || r.Score != a.Score+b.Score || r.Travel != a.Travel+b.Travel {
		t.Fatalf("got %+v from %+v and %+v", r, a, b)
	}
	sol.Routes[3] = []Stop{{2, Drop}}
	if r := p.Evaluate(sol); r.Valid {
		t.Fatal("one invalid route should invalidate the solution")
	}
}

func TestBetter(t *testing.T) {
	if !Better(Result{Score: 200, Travel: 90}, Result{Score: 100, Travel: 10}) {
		t.Error("higher score should win")
	}
	if !Better(Result{Score: 100, Travel: 10}, Result{Score: 100, Travel: 11}) {
		t.Error("fewer minutes should break ties")
	}
	if Better(Result{Score: 100, Travel: 10}, Result{Score: 100, Travel: 10}) {
		t.Error("equal results are not better")
	}
}

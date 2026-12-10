package rush

import (
	"slices"
	"testing"
)

func TestInsertPair(t *testing.T) {
	got := insertPair([]Stop{{0, Pickup}, {0, Drop}}, 1, 1, 2)
	want := []Stop{{0, Pickup}, {1, Pickup}, {0, Drop}, {1, Drop}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestBestInsertBeatsEveryOtherPosition(t *testing.T) {
	p := loadTier2(t)
	sol := p.Greedy()
	d := 0
	for len(sol.Routes[d]) == 0 {
		d++
	}
	o := sol.Routes[d][0].Order
	rest := withoutOrder(sol.Routes[d], o)
	_, best, ok := newAnnealer(p, 1).bestInsert(d, rest, o)
	if !ok {
		t.Fatal("no valid insertion")
	}
	for i := 0; i <= len(rest); i++ {
		for j := i; j <= len(rest); j++ {
			if r := p.Simulate(d, insertPair(rest, o, i, j)); r.Valid && Better(r, best) {
				t.Fatalf("position (%d,%d) beats bestInsert: %+v vs %+v", i, j, r, best)
			}
		}
	}
}

func TestPolishLeavesNoImprovingSingleMove(t *testing.T) {
	p := loadTier2(t)
	a := newAnnealer(p, 1)
	sol := a.polish(p.Greedy())
	checkSolution(t, p, sol)
	cur := p.Evaluate(sol)
	for o := range p.Target {
		from := a.owner(sol, o)
		for d := range sol.Routes {
			trial := sol.Clone()
			if from >= 0 {
				trial.Routes[from] = withoutOrder(trial.Routes[from], o)
			}
			if r, _, ok := a.bestInsert(d, trial.Routes[d], o); ok {
				trial.Routes[d] = r
				if res := p.Evaluate(trial); Better(res, cur) {
					t.Fatalf("moving order %d to driver %d improves %+v to %+v", o, d, cur, res)
				}
			}
		}
	}
	t.Logf("greedy+polish: %d points, %d travel min", cur.Score, cur.Travel)
}

func TestAnnealImprovesAndIsReproducible(t *testing.T) {
	for _, p := range []*Problem{loadTier1(t), loadTier2(t)} {
		start := p.Greedy()
		cfg := AnnealConfig{Iters: 100_000, T0: 50, TEnd: 0.1, Seed: 7}
		sol, r := p.Anneal(start, cfg)
		checkSolution(t, p, sol)
		if !r.Valid || !Better(r, p.Evaluate(start)) {
			t.Fatalf("%s: anneal did not improve on greedy: %+v", p.World.Instance, r)
		}
		if _, again := p.Anneal(start, cfg); again.Score != r.Score || again.Travel != r.Travel {
			t.Fatalf("%s: same seed gave %d/%d then %d/%d", p.World.Instance, r.Score, r.Travel, again.Score, again.Travel)
		}
		t.Logf("%s anneal: %d points, %d travel min", p.World.Instance, r.Score, r.Travel)
	}
}

func TestSolvePassesTiers(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	cases := []struct {
		p    *Problem
		pass int
	}{{loadTier1(t), 914}, {loadTier2(t), 4586}, {loadTier3(t), 8127}}
	for _, c := range cases {
		sol, r, _ := c.p.Solve(4, AnnealConfig{Iters: 500_000, T0: 50, TEnd: 0.1, Seed: 1})
		checkSolution(t, c.p, sol)
		if r.Score < c.pass {
			t.Fatalf("%s: score %d below pass mark %d", c.p.World.Instance, r.Score, c.pass)
		}
		t.Logf("%s solve: %d points, %d travel min", c.p.World.Instance, r.Score, r.Travel)
	}
}

package rush

import (
	"encoding/json"
	"strings"
	"testing"
)

func loadTier3(t *testing.T) *Problem { return load(t, "world-tier-3.json") }

func TestParseTier3(t *testing.T) {
	p := loadTier3(t)
	w := p.World
	if w.Instance != "tier3-05" || w.ShiftEnd != 300 || !w.PowerupsEnabled || w.Coins != 0 {
		t.Fatalf("instance %q shift_end %d powerups %v coins %d", w.Instance, w.ShiftEnd, w.PowerupsEnabled, w.Coins)
	}
	if len(w.Nodes) != 400 || len(w.Edges) != 512 || len(w.Orders) != 250 || len(p.Drivers) != 14 {
		t.Fatalf("nodes %d edges %d orders %d drivers %d", len(w.Nodes), len(w.Edges), len(w.Orders), len(p.Drivers))
	}
	if loadTier2(t).World.PowerupsEnabled {
		t.Fatal("tier 2 must not enable power-ups")
	}
}

func TestCoinsAndCocktailGain(t *testing.T) {
	coins := map[int]int{80: 100, 90: 100, 91: 50, 100: 50, 101: 0}
	for drop, want := range coins {
		if got := CoinsFor(drop, 100); got != want {
			t.Errorf("CoinsFor(%d, 100) = %d, want %d", drop, got, want)
		}
	}
	gains := map[int]int{100: 0, 104: 20, 115: 75, 116: 75, 120: 55, 130: 5, 131: 0, 150: 0}
	for drop, want := range gains {
		if got := CocktailGain(drop, 100); got != want {
			t.Errorf("CocktailGain(%d, 100) = %d, want %d", drop, got, want)
		}
	}
}

func TestAffordableLedger(t *testing.T) {
	earned := []delivery{{0, 10}, {1, 20}}
	coins := []int{100, 100}
	buy := func(ts ...int) []Powerup {
		var out []Powerup
		for _, t := range ts {
			out = append(out, Powerup{T: t, Type: "cactus_cocktail"})
		}
		return out
	}
	cases := []struct {
		name string
		buys []Powerup
		ok   bool
	}{
		{"nothing earned yet", buy(10), false},
		{"after first dropoff", buy(11), false},
		{"after both dropoffs", buy(21), true},
		{"two need 300", buy(21, 21), false},
	}
	for _, c := range cases {
		if got := affordable(0, earned, coins, c.buys); got != c.ok {
			t.Errorf("%s: got %v want %v", c.name, got, c.ok)
		}
	}
	if !affordable(150, earned, coins, buy(5)) {
		t.Error("150 starting coins should buy one cocktail at t=5")
	}
}

// coinProblem is the sample line S0 -5- T1 -5- F1 with power-ups on: an early order funds a
// cocktail for a late one.
func coinProblem(t *testing.T) *Problem {
	p := sampleProblem(t, 200,
		Order{ID: "early", Target: "T1", Fence: "F1", ReadyAt: 0, Deadline: 100},
		Order{ID: "early2", Target: "T1", Fence: "F1", ReadyAt: 0, Deadline: 100},
		Order{ID: "late", Target: "T1", Fence: "F1", ReadyAt: 50, Deadline: 40},
	)
	p.World.PowerupsEnabled = true
	return p
}

func TestPlanCocktailsFundsLateDelivery(t *testing.T) {
	p := coinProblem(t)
	sol := p.EmptySolution()
	sol.Unassigned = nil
	sol.Routes[0] = []Stop{{0, Pickup}, {1, Pickup}, {0, Drop}, {1, Drop}, {2, Pickup}, {2, Drop}}
	r, buys := p.Final(sol)
	if len(buys) != 1 || buys[0].Order != "late" || buys[0].T != 54 {
		t.Fatalf("buys %+v", buys)
	}
	if r.Score != 300 {
		t.Fatalf("final score %d", r.Score)
	}
	rep := Validate(p, p.BuildPlan(sol))
	if len(rep.Errors) != 0 || len(rep.Skipped) != 0 || rep.Score != r.Score || rep.Powerups != 1 || rep.Coins != 50 {
		t.Fatalf("validator %+v, final %d", rep, r.Score)
	}
}

func TestPowerupsIgnoredWhenDisabled(t *testing.T) {
	p := coinProblem(t)
	p.World.PowerupsEnabled = false
	sol := p.EmptySolution()
	sol.Unassigned = nil
	sol.Routes[0] = []Stop{{0, Pickup}, {1, Pickup}, {0, Drop}, {1, Drop}, {2, Pickup}, {2, Drop}}
	if buys, gained := p.PlanCocktails(sol); buys != nil || gained != 0 {
		t.Fatalf("got %+v, %d", buys, gained)
	}
}

func TestPowerupJSONShape(t *testing.T) {
	cases := map[string]Powerup{
		`{"t":54,"type":"cactus_cocktail","order":"O-0001"}`: {T: 54, Type: "cactus_cocktail", Order: "O-0001"},
		`{"t":9,"type":"extra_satchel","driver":"hauler-1"}`: {T: 9, Type: "extra_satchel", Driver: "hauler-1"},
	}
	for want, pu := range cases {
		got, err := json.Marshal(pu)
		if err != nil || string(got) != want {
			t.Errorf("got %s, %v; want %s", got, err, want)
		}
	}
}

func TestValidatePowerups(t *testing.T) {
	p := coinProblem(t)
	route := []Command{
		{T: 5, Cmd: "go", To: "T1"}, {T: 5, Cmd: "pickup", Order: "early"}, {T: 5, Cmd: "pickup", Order: "early2"},
		{T: 10, Cmd: "go", To: "F1"}, {T: 10, Cmd: "dropoff", Order: "early"}, {T: 10, Cmd: "dropoff", Order: "early2"},
		{T: 50, Cmd: "go", To: "T1"}, {T: 50, Cmd: "pickup", Order: "late"},
		{T: 55, Cmd: "go", To: "F1"}, {T: 55, Cmd: "dropoff", Order: "late"},
	}
	cases := []struct {
		name    string
		pu      Powerup
		score   int
		skipped string
	}{
		{"affordable cocktail", Powerup{T: 54, Type: "cactus_cocktail", Order: "late"}, 300, ""},
		{"same-minute dropoff cannot fund", Powerup{T: 10, Type: "cactus_cocktail", Order: "late"}, 225, "costs 150, have 0"},
		{"unknown order", Powerup{T: 54, Type: "cactus_cocktail", Order: "nope"}, 225, "unknown order"},
		{"unknown type", Powerup{T: 54, Type: "lasso", Order: "late"}, 225, "unknown type"},
		{"satchel too expensive", Powerup{T: 54, Type: "extra_satchel", Driver: "speedster-1"}, 225, "costs 400"},
	}
	for _, c := range cases {
		rep := Validate(p, Plan{Instance: "tier1-sample", Routes: map[string][]Command{"speedster-1": route}, Powerups: []Powerup{c.pu}})
		if len(rep.Errors) != 0 || rep.Score != c.score {
			t.Errorf("%s: got %+v", c.name, rep)
		}
		if c.skipped == "" && len(rep.Skipped) != 0 || c.skipped != "" && (len(rep.Skipped) != 1 || !strings.Contains(rep.Skipped[0], c.skipped)) {
			t.Errorf("%s: skipped %v", c.name, rep.Skipped)
		}
	}
}

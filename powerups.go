package rush

import (
	"cmp"
	"slices"
)

type Powerup struct {
	T      int    `json:"t"`
	Type   string `json:"type"`
	Order  string `json:"order,omitempty"`
	Driver string `json:"driver,omitempty"`
}

type delivery struct {
	order, drop int
}

func (p *Problem) deliveries(sol Solution) []delivery {
	var out []delivery
	for d, stops := range sol.Routes {
		r := p.Simulate(d, stops)
		for i, s := range stops {
			if s.Kind == Drop {
				out = append(out, delivery{s.Order, r.Action[i]})
			}
		}
	}
	return out
}

// affordable checks the coin ledger: each purchase at t is paid from the starting coins plus coins
// from dropoffs strictly before t, less every purchase made at or before t.
func affordable(start int, earned []delivery, coins []int, buys []Powerup) bool {
	slices.SortFunc(buys, func(a, b Powerup) int { return cmp.Compare(a.T, b.T) })
	balance, e := start, 0
	for i, b := range buys {
		for e < len(earned) && earned[e].drop < b.T {
			balance += coins[e]
			e++
		}
		balance -= CocktailCost
		if (i+1 == len(buys) || buys[i+1].T != b.T) && balance < 0 {
			return false
		}
	}
	return true
}

// PlanCocktails buys a cactus cocktail one minute before each late delivery it improves, biggest
// gain first, keeping each purchase only if the ledger stays solvent. It returns the purchases and
// the points they add.
func (p *Problem) PlanCocktails(sol Solution) ([]Powerup, int) {
	if !p.World.PowerupsEnabled {
		return nil, 0
	}
	ds := p.deliveries(sol)
	slices.SortFunc(ds, func(a, b delivery) int { return cmp.Compare(a.drop, b.drop) })
	coins := make([]int, len(ds))
	type cand struct {
		delivery
		gain int
	}
	var cands []cand
	for i, d := range ds {
		dl := p.World.Orders[d.order].Deadline
		coins[i] = CoinsFor(d.drop, dl)
		if g := CocktailGain(d.drop, dl); g > 0 && d.drop >= 1 {
			cands = append(cands, cand{d, g})
		}
	}
	slices.SortStableFunc(cands, func(a, b cand) int {
		return cmp.Or(cmp.Compare(b.gain, a.gain), cmp.Compare(a.drop, b.drop))
	})
	var buys []Powerup
	gained := 0
	for _, c := range cands {
		trial := append(slices.Clone(buys), Powerup{T: c.drop - 1, Type: "cactus_cocktail", Order: p.World.Orders[c.order].ID})
		if affordable(p.World.Coins, ds, coins, trial) {
			buys, gained = trial, gained+c.gain
		}
	}
	slices.SortStableFunc(buys, func(a, b Powerup) int { return cmp.Compare(a.T, b.T) })
	return buys, gained
}

// Final is the plan's true score: routes plus the cocktails PlanCocktails can actually afford.
func (p *Problem) Final(sol Solution) (Result, []Powerup) {
	r := p.Evaluate(sol)
	buys, gained := p.PlanCocktails(sol)
	r.Score += gained
	return r, buys
}

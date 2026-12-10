package rush

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
)

type AnnealConfig struct {
	Iters int
	T0    float64
	TEnd  float64
	Seed  uint64
	// Lambda prices one coin in points while searching; it only matters when power-ups are enabled.
	Lambda float64
}

type annealer struct {
	p      *Problem
	rng    *rand.Rand
	state  []orderState
	seen   []bool
	lambda float64
}

func newAnnealer(p *Problem, seed uint64) *annealer {
	return &annealer{
		p:     p,
		rng:   rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)),
		state: make([]orderState, len(p.Target)),
		seen:  make([]bool, len(p.Target)),
	}
}

// energy folds the travel tie-break into the score at well under one point.
func energy(value float64, travel int) float64 { return value - float64(travel)/1000 }

func (a *annealer) eval(d int, stops []Stop) Result {
	var r Result
	a.p.simulate(d, stops, &r, a.state, a.lambda)
	return r
}

func (a *annealer) pickupFirst(stops []Stop) bool {
	for _, s := range stops {
		a.seen[s.Order] = false
	}
	for _, s := range stops {
		if s.Kind == Pickup {
			a.seen[s.Order] = true
		} else if !a.seen[s.Order] {
			return false
		}
	}
	return true
}

func withoutOrder(stops []Stop, o int) []Stop {
	return slices.DeleteFunc(slices.Clone(stops), func(s Stop) bool { return s.Order == o })
}

func insertPair(stops []Stop, o, i, j int) []Stop {
	out := make([]Stop, 0, len(stops)+2)
	out = append(out, stops[:i]...)
	out = append(out, Stop{o, Pickup})
	out = append(out, stops[i:j]...)
	out = append(out, Stop{o, Drop})
	return append(out, stops[j:]...)
}

// bestInsert tries every pickup/drop position pair for order o in driver d's route.
func (a *annealer) bestInsert(d int, stops []Stop, o int) ([]Stop, Result, bool) {
	n := len(stops)
	buf := make([]Stop, n+2)
	var best []Stop
	var bestR Result
	for i := 0; i <= n; i++ {
		for j := i; j <= n; j++ {
			copy(buf, stops[:i])
			buf[i] = Stop{o, Pickup}
			copy(buf[i+1:], stops[i:j])
			buf[j+1] = Stop{o, Drop}
			copy(buf[j+2:], stops[j:])
			if r := a.eval(d, buf); r.Valid && (best == nil || betterAdj(r, bestR)) {
				best, bestR = slices.Clone(buf), r
			}
		}
	}
	return best, bestR, best != nil
}

func (a *annealer) randomInsert(stops []Stop, o int) []Stop {
	i := a.rng.IntN(len(stops) + 1)
	j := i + a.rng.IntN(len(stops)-i+1)
	return insertPair(stops, o, i, j)
}

// candidate replaces up to two routes and, when un is non-nil, the unassigned list.
type candidate struct {
	d      [2]int
	routes [2][]Stop
	un     []int
}

func (a *annealer) owner(sol Solution, o int) int {
	for d, r := range sol.Routes {
		for _, s := range r {
			if s.Order == o {
				return d
			}
		}
	}
	return -1
}

func (a *annealer) randomAssigned(sol Solution) (d, o int, ok bool) {
	for range 8 {
		d = a.rng.IntN(len(sol.Routes))
		if r := sol.Routes[d]; len(r) > 0 {
			return d, r[a.rng.IntN(len(r))].Order, true
		}
	}
	return 0, 0, false
}

func (a *annealer) move(sol Solution) (candidate, bool) {
	nd := len(sol.Routes)
	one := func(d int, r []Stop) candidate { return candidate{d: [2]int{d, -1}, routes: [2][]Stop{r}} }
	roll := a.rng.IntN(100)
	if len(sol.Unassigned) > 0 && roll >= 90 {
		k := a.rng.IntN(len(sol.Unassigned))
		d := a.rng.IntN(nd)
		r, _, ok := a.bestInsert(d, sol.Routes[d], sol.Unassigned[k])
		c := one(d, r)
		c.un = slices.Delete(slices.Clone(sol.Unassigned), k, k+1)
		return c, ok
	}
	d, o, ok := a.randomAssigned(sol)
	if !ok {
		return candidate{}, false
	}
	stops := sol.Routes[d]
	n := len(stops)
	switch {
	case roll < 30:
		s := slices.Clone(stops)
		i := a.rng.IntN(n)
		st := s[i]
		s = slices.Delete(s, i, i+1)
		return one(d, slices.Insert(s, a.rng.IntN(n), st)), true
	case roll < 55:
		s := slices.Clone(stops)
		i, j := a.rng.IntN(n), a.rng.IntN(n)
		s[i], s[j] = s[j], s[i]
		return one(d, s), true
	case roll < 75:
		to := a.rng.IntN(nd)
		if to == d {
			return one(d, a.randomInsert(withoutOrder(stops, o), o)), true
		}
		return candidate{d: [2]int{d, to}, routes: [2][]Stop{withoutOrder(stops, o), a.randomInsert(sol.Routes[to], o)}}, true
	case roll < 82:
		to := a.rng.IntN(nd)
		if to == d {
			r, _, ok := a.bestInsert(d, withoutOrder(stops, o), o)
			return one(d, r), ok
		}
		r, _, ok := a.bestInsert(to, sol.Routes[to], o)
		return candidate{d: [2]int{d, to}, routes: [2][]Stop{withoutOrder(stops, o), r}}, ok
	case roll < 87:
		d2, o2, ok := a.randomAssigned(sol)
		if !ok || d2 == d {
			return candidate{}, false
		}
		r1 := a.randomInsert(withoutOrder(stops, o), o2)
		r2 := a.randomInsert(withoutOrder(sol.Routes[d2], o2), o)
		return candidate{d: [2]int{d, d2}, routes: [2][]Stop{r1, r2}}, true
	default:
		c := one(d, withoutOrder(stops, o))
		c.un = append(slices.Clone(sol.Unassigned), o)
		return c, true
	}
}

func (p *Problem) Anneal(start Solution, cfg AnnealConfig) (Solution, Result) {
	a := newAnnealer(p, cfg.Seed)
	a.lambda = cfg.Lambda
	cur := start.Clone()
	routeR := make([]Result, len(cur.Routes))
	value, travel := 0.0, 0
	for d, r := range cur.Routes {
		routeR[d] = a.eval(d, r)
		value += float64(routeR[d].Score) + routeR[d].Bonus
		travel += routeR[d].Travel
	}
	best, bestEnergy := cur.Clone(), energy(value, travel)
	alpha := math.Pow(cfg.TEnd/cfg.T0, 1/float64(cfg.Iters))
	temp := cfg.T0
	var newR [2]Result
	for range cfg.Iters {
		temp *= alpha
		c, ok := a.move(cur)
		if !ok {
			continue
		}
		nv, nt := value, travel
		for k, d := range c.d {
			if d < 0 {
				continue
			}
			if !a.pickupFirst(c.routes[k]) {
				ok = false
				break
			}
			if newR[k] = a.eval(d, c.routes[k]); !newR[k].Valid {
				ok = false
				break
			}
			nv += float64(newR[k].Score-routeR[d].Score) + newR[k].Bonus - routeR[d].Bonus
			nt += newR[k].Travel - routeR[d].Travel
		}
		if !ok {
			continue
		}
		delta := energy(nv, nt) - energy(value, travel)
		if delta < 0 && a.rng.Float64() >= math.Exp(delta/temp) {
			continue
		}
		for k, d := range c.d {
			if d >= 0 {
				cur.Routes[d], routeR[d] = c.routes[k], newR[k]
			}
		}
		if c.un != nil {
			cur.Unassigned = c.un
		}
		value, travel = nv, nt
		if e := energy(value, travel); e > bestEnergy {
			best, bestEnergy = cur.Clone(), e
		}
	}
	best = a.polish(best)
	r, _ := p.Final(best)
	return best, r
}

// polish moves each order to its best position across all drivers (or adds it, if unassigned)
// until no single move improves the solution.
func (a *annealer) polish(sol Solution) Solution {
	p := a.p
	routeR := make([]Result, len(sol.Routes))
	for d, r := range sol.Routes {
		routeR[d] = a.eval(d, r)
	}
	for improved := true; improved; {
		improved = false
		for o := range p.Target {
			from := a.owner(sol, o)
			base := slices.Clone(sol.Routes)
			baseR := slices.Clone(routeR)
			if from >= 0 {
				base[from] = withoutOrder(sol.Routes[from], o)
				baseR[from] = a.eval(from, base[from])
			}
			cur := Result{}
			for d := range sol.Routes {
				cur.Score += routeR[d].Score
				cur.Bonus += routeR[d].Bonus
				cur.Travel += routeR[d].Travel
			}
			for d := range sol.Routes {
				r, rr, ok := a.bestInsert(d, base[d], o)
				if !ok {
					continue
				}
				total := cur
				total.Score += rr.Score - routeR[d].Score
				total.Bonus += rr.Bonus - routeR[d].Bonus
				total.Travel += rr.Travel - routeR[d].Travel
				if from >= 0 && from != d {
					total.Score += baseR[from].Score - routeR[from].Score
					total.Bonus += baseR[from].Bonus - routeR[from].Bonus
					total.Travel += baseR[from].Travel - routeR[from].Travel
				}
				if !betterAdj(total, cur) {
					continue
				}
				if from >= 0 && from != d {
					sol.Routes[from], routeR[from] = base[from], baseR[from]
				}
				if from < 0 {
					sol.Unassigned = slices.DeleteFunc(slices.Clone(sol.Unassigned), func(u int) bool { return u == o })
				}
				sol.Routes[d], routeR[d] = r, rr
				from, improved = d, true
				base = slices.Clone(sol.Routes)
				baseR = slices.Clone(routeR)
				base[d] = withoutOrder(r, o)
				baseR[d] = a.eval(d, base[d])
				cur = total
			}
		}
	}
	return sol
}

// Lambdas are the coin prices that Solve cycles through across runs when power-ups are enabled:
// from "coins are plentiful" (0) to roughly the break-even of a full 75-point cocktail.
var Lambdas = []float64{0, 0.1, 0.2, 0.35}

// Solve anneals from the greedy start in parallel runs seeded Seed, Seed+1, ... and keeps the
// best by final score; ties go to the lowest seed so the output is reproducible. With power-ups
// enabled, run i searches with coin price Lambdas[i%len(Lambdas)].
func (p *Problem) Solve(runs int, cfg AnnealConfig) (Solution, Result, uint64) {
	start := p.Greedy()
	sols := make([]Solution, runs)
	results := make([]Result, runs)
	var wg sync.WaitGroup
	for i := range runs {
		wg.Go(func() {
			c := cfg
			c.Seed = cfg.Seed + uint64(i)
			if p.World.PowerupsEnabled {
				c.Lambda = Lambdas[i%len(Lambdas)]
			}
			sols[i], results[i] = p.Anneal(start, c)
		})
	}
	wg.Wait()
	bi := 0
	for i := range runs {
		if Better(results[i], results[bi]) {
			bi = i
		}
	}
	return sols[bi], results[bi], cfg.Seed + uint64(bi)
}

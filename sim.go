package rush

import "math"

type Kind uint8

const (
	Pickup Kind = iota
	Drop
)

type Stop struct {
	Order int
	Kind  Kind
}

// Solution holds one stop list per driver, indexed like Problem.Drivers.
type Solution struct {
	Routes     [][]Stop
	Unassigned []int
}

func (p *Problem) EmptySolution() Solution {
	un := make([]int, len(p.Target))
	for i := range un {
		un[i] = i
	}
	return Solution{Routes: make([][]Stop, len(p.Drivers)), Unassigned: un}
}

func (s Solution) Clone() Solution {
	routes := make([][]Stop, len(s.Routes))
	for i, r := range s.Routes {
		routes[i] = append([]Stop(nil), r...)
	}
	return Solution{Routes: routes, Unassigned: append([]int(nil), s.Unassigned...)}
}

const InvalidScore = math.MinInt32

type Result struct {
	Score  int
	Travel int
	Valid  bool
	Coins  int
	// Bonus is the search's estimate of what cactus cocktails add, net of their coin price.
	Bonus  float64
	Arrive []int
	Action []int
}

// Better is the grader's ordering: higher score, then fewer travel minutes.
func Better(a, b Result) bool {
	return a.Score > b.Score || (a.Score == b.Score && a.Travel < b.Travel)
}

// betterAdj is Better with the estimated power-up bonus counted as score.
func betterAdj(a, b Result) bool {
	av, bv := float64(a.Score)+a.Bonus, float64(b.Score)+b.Bonus
	return av > bv || (av == bv && a.Travel < b.Travel)
}

func Points(action, deadline int) int {
	return max(20, 100-5*max(0, action-deadline))
}

const (
	CocktailCost    = 150
	CocktailMinutes = 15
)

// CoinsFor uses the original deadline; whether a cocktail's extension also earns coins is unstated.
func CoinsFor(action, deadline int) int {
	switch {
	case action <= deadline-10:
		return 100
	case action <= deadline:
		return 50
	}
	return 0
}

func CocktailGain(action, deadline int) int {
	return Points(action, deadline+CocktailMinutes) - Points(action, deadline)
}

func (p *Problem) dest(s Stop) int {
	if s.Kind == Pickup {
		return p.Target[s.Order]
	}
	return p.Fence[s.Order]
}

// Simulate replays driver d's stops from its start and records each stop's arrival and action time.
func (p *Problem) Simulate(d int, stops []Stop) Result {
	r := Result{Arrive: make([]int, len(stops)), Action: make([]int, len(stops))}
	p.simulate(d, stops, &r, make([]orderState, len(p.Target)), 0)
	return r
}

// Evaluate totals every route; it is invalid if any route is.
func (p *Problem) Evaluate(sol Solution) Result {
	total := Result{Valid: true}
	state := make([]orderState, len(p.Target))
	for d, stops := range sol.Routes {
		var r Result
		p.simulate(d, stops, &r, state, 0)
		if !r.Valid {
			return Result{Score: InvalidScore}
		}
		total.Score += r.Score
		total.Travel += r.Travel
		total.Coins += r.Coins
	}
	return total
}

type orderState uint8

const (
	waiting orderState = iota
	carried
	delivered
)

// simulate skips recording when r.Arrive is nil so the annealer avoids allocating; state is scratch
// space and only the entries for orders on this route are reset. lambda prices a coin in points:
// with power-ups enabled, each coin earned adds lambda and each delivery a cocktail would improve
// adds its gain less the cocktail's price.
func (p *Problem) simulate(d int, stops []Stop, r *Result, state []orderState, lambda float64) {
	v := &p.Drivers[d]
	for _, s := range stops {
		state[s.Order] = waiting
	}
	node, t, load := v.Start, 0, 0
	r.Score, r.Travel, r.Valid, r.Coins, r.Bonus = 0, 0, false, 0, 0
	powerups := p.World.PowerupsEnabled
	for i, s := range stops {
		dest := p.dest(s)
		step := v.Dist[node][dest]
		if step == Unreachable {
			r.Score = InvalidScore
			return
		}
		arrive := t + step
		r.Travel += step
		node = dest
		action := arrive
		o := &p.World.Orders[s.Order]
		if s.Kind == Pickup {
			action = max(arrive, o.ReadyAt)
			if load == v.Class.Capacity || state[s.Order] != waiting {
				r.Score = InvalidScore
				return
			}
			state[s.Order] = carried
			load++
		} else {
			if state[s.Order] != carried {
				r.Score = InvalidScore
				return
			}
			state[s.Order] = delivered
			load--
			r.Score += Points(action, o.Deadline)
			if powerups {
				coins := CoinsFor(action, o.Deadline)
				r.Coins += coins
				r.Bonus += lambda*float64(coins) + max(0, float64(CocktailGain(action, o.Deadline))-lambda*CocktailCost)
			}
		}
		t = action
		if t > p.World.ShiftEnd {
			r.Score = InvalidScore
			return
		}
		if r.Arrive != nil {
			r.Arrive[i], r.Action[i] = arrive, action
		}
	}
	if load != 0 {
		r.Score = InvalidScore
		return
	}
	r.Valid = true
}

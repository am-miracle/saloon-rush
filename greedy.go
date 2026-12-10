package rush

import "slices"

// pickupValue is the heuristic worth of a pickup: the 100 points it could eventually earn.
const pickupValue = 100

type greedyDriver struct {
	node, t, load int
	carrying      []int
	done          bool
}

// Greedy advances whichever driver is earliest in time, giving it the legal next stop with the
// best points per minute, until no driver has a stop that fits in the shift.
func (p *Problem) Greedy() Solution {
	n := len(p.Target)
	assigned := make([]bool, n)
	sol := Solution{Routes: make([][]Stop, len(p.Drivers))}
	ds := make([]greedyDriver, len(p.Drivers))
	for d, v := range p.Drivers {
		ds[d].node = v.Start
	}
	for {
		d := -1
		for i := range ds {
			if !ds[i].done && (d < 0 || ds[i].t < ds[d].t) {
				d = i
			}
		}
		if d < 0 {
			break
		}
		g, v := &ds[d], &p.Drivers[d]
		best, bestRate, bestFinish := Stop{}, -1.0, 0
		consider := func(s Stop) {
			o := p.World.Orders[s.Order]
			step := v.Dist[g.node][p.dest(s)]
			if step == Unreachable {
				return
			}
			finish, value := g.t+step, pickupValue
			if s.Kind == Pickup {
				finish = max(finish, o.ReadyAt)
			} else {
				value = Points(finish, o.Deadline)
			}
			if finish > p.World.ShiftEnd {
				return
			}
			if rate := float64(value) / float64(max(1, finish-g.t)); rate > bestRate {
				best, bestRate, bestFinish = s, rate, finish
			}
		}
		for _, o := range g.carrying {
			consider(Stop{o, Drop})
		}
		if g.load < v.Class.Capacity {
			for o := range n {
				if !assigned[o] {
					consider(Stop{o, Pickup})
				}
			}
		}
		if bestRate < 0 {
			g.done = true
			continue
		}
		sol.Routes[d] = append(sol.Routes[d], best)
		g.node, g.t = p.dest(best), bestFinish
		if best.Kind == Pickup {
			assigned[best.Order] = true
			g.carrying = append(g.carrying, best.Order)
			g.load++
		} else {
			g.carrying = slices.DeleteFunc(g.carrying, func(o int) bool { return o == best.Order })
			g.load--
		}
	}
	// Bags still carried at shift end could not be delivered in time; drop those orders entirely.
	for d := range ds {
		for _, o := range ds[d].carrying {
			assigned[o] = false
			sol.Routes[d] = slices.DeleteFunc(sol.Routes[d], func(s Stop) bool { return s.Order == o })
		}
	}
	for o := range n {
		if !assigned[o] {
			sol.Unassigned = append(sol.Unassigned, o)
		}
	}
	return sol
}

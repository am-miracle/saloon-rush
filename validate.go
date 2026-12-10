package rush

import "fmt"

type Report struct {
	Score     int
	Delivered int
	Late      int
	Travel    int
	Coins     int
	Powerups  int
	Errors    []string
	Skipped   []string
}

var powerupCost = map[string]int{"big_belly_burger": 300, "cactus_cocktail": 150, "extra_satchel": 400}

type replayDriver struct {
	v        *Vehicle
	cmds     []Command
	next     int
	pos      string
	prevT    int
	carrying map[string]bool
	dead     bool
	extra    int
}

// Validate replays a plan with the grader's published rules. It deliberately shares nothing with
// Simulate except the distance tables, so the two act as cross-checks. Commands from all drivers
// are interleaved by time (ties in driver order), so a contested bag goes to whoever lifts it first.
// Power-ups run before route commands at the same minute, so only strictly earlier dropoffs pay for
// them, and coins are earned against the original deadline; both are the conservative readings.
// Big Belly Burger is not modelled and is reported as skipped.
func Validate(p *Problem, plan Plan) Report {
	var rep Report
	w := p.World
	if plan.Instance != w.Instance {
		rep.Errors = append(rep.Errors, fmt.Sprintf("instance %q does not match %q", plan.Instance, w.Instance))
		return rep
	}
	ds := make([]*replayDriver, len(p.Drivers))
	byID := map[string]bool{}
	for i := range p.Drivers {
		v := &p.Drivers[i]
		byID[v.ID] = true
		ds[i] = &replayDriver{v: v, cmds: plan.Routes[v.ID], pos: w.Nodes[v.Start].ID, carrying: map[string]bool{}}
	}
	for id := range plan.Routes {
		if !byID[id] {
			rep.Errors = append(rep.Errors, fmt.Sprintf("unknown driver %q", id))
			return rep
		}
	}
	orders := map[string]Order{}
	for _, o := range w.Orders {
		orders[o.ID] = o
	}
	for _, d := range ds {
		for _, c := range d.cmds {
			if _, ok := orders[c.Order]; c.Cmd != "go" && !ok {
				rep.Errors = append(rep.Errors, fmt.Sprintf("%s: unknown order %q", d.v.ID, c.Order))
				return rep
			}
			if _, ok := p.Index[c.To]; c.Cmd == "go" && !ok {
				rep.Errors = append(rep.Errors, fmt.Sprintf("%s: unknown node %q", d.v.ID, c.To))
				return rep
			}
		}
	}
	lifted := map[string]bool{}
	deadline := map[string]int{}
	for _, o := range w.Orders {
		deadline[o.ID] = o.Deadline
	}
	driverByID := map[string]*replayDriver{}
	for _, d := range ds {
		driverByID[d.v.ID] = d
	}
	rep.Coins = w.Coins
	pu := 0
	for {
		var d *replayDriver
		for _, cand := range ds {
			if !cand.dead && cand.next < len(cand.cmds) && (d == nil || cand.cmds[cand.next].T < d.cmds[d.next].T) {
				d = cand
			}
		}
		if pu < len(plan.Powerups) && (d == nil || plan.Powerups[pu].T <= d.cmds[d.next].T) {
			u := plan.Powerups[pu]
			skip := func(why string) {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("powerups[%d] %s t=%d %s%s: %s", pu, u.Type, u.T, u.Order, u.Driver, why))
			}
			cost, known := powerupCost[u.Type]
			_, isOrder := orders[u.Order]
			target := driverByID[u.Driver]
			switch {
			case !w.PowerupsEnabled:
				skip("power-ups are not enabled for this instance")
			case !known:
				skip("unknown type")
			case pu > 0 && u.T < plan.Powerups[pu-1].T:
				skip("out of time order")
			case u.T < 0 || u.T > w.ShiftEnd:
				skip("t outside shift")
			case u.Type == "cactus_cocktail" && !isOrder:
				skip("unknown order")
			case u.Type != "cactus_cocktail" && target == nil:
				skip("unknown driver")
			case rep.Coins < cost:
				skip(fmt.Sprintf("costs %d, have %d coins", cost, rep.Coins))
			case u.Type == "big_belly_burger":
				skip("not modelled by this validator")
			default:
				rep.Coins -= cost
				rep.Powerups++
				if u.Type == "cactus_cocktail" {
					deadline[u.Order] += 15
				} else {
					target.extra += 2
				}
			}
			pu++
			continue
		}
		if d == nil {
			break
		}
		i, c := d.next, d.cmds[d.next]
		d.next++
		o := orders[c.Order]
		var why string
		switch {
		case c.T < d.prevT || c.T > w.ShiftEnd:
			why = fmt.Sprintf("t outside [%d, %d]", d.prevT, w.ShiftEnd)
		case c.Cmd == "go":
			walk := d.v.Dist[p.Index[d.pos]][p.Index[c.To]]
			if walk == Unreachable || c.T < d.prevT+walk {
				why = fmt.Sprintf("walk %s->%s takes %d min, earliest t=%d", d.pos, c.To, walk, d.prevT+walk)
				break
			}
			rep.Travel += walk
			d.pos = c.To
		case c.Cmd == "pickup":
			switch {
			case d.pos != o.Target:
				why = fmt.Sprintf("at %s, table is %s", d.pos, o.Target)
			case c.T < o.ReadyAt:
				why = fmt.Sprintf("ready_at is %d", o.ReadyAt)
			case lifted[o.ID]:
				why = "bag already lifted"
			case len(d.carrying) >= d.v.Class.Capacity+d.extra:
				why = "satchel full"
			default:
				lifted[o.ID], d.carrying[o.ID] = true, true
			}
		case c.Cmd == "dropoff":
			switch {
			case d.pos != o.Fence:
				why = fmt.Sprintf("at %s, fence is %s", d.pos, o.Fence)
			case !d.carrying[o.ID]:
				why = "not carrying this bag"
			default:
				delete(d.carrying, o.ID)
				rep.Delivered++
				dl := deadline[o.ID]
				if c.T > dl {
					rep.Late++
				}
				rep.Score += max(20, 100-5*max(0, c.T-dl))
				switch {
				case c.T <= o.Deadline-10:
					rep.Coins += 100
				case c.T <= o.Deadline:
					rep.Coins += 50
				}
			}
		default:
			why = "unknown command"
		}
		if why != "" {
			rep.Errors = append(rep.Errors, fmt.Sprintf("%s[%d] %s t=%d: %s", d.v.ID, i, c.Cmd, c.T, why))
			d.dead = true
			continue
		}
		d.prevT = c.T
	}
	return rep
}

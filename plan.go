package rush

import (
	"encoding/json"
	"os"
)

type Command struct {
	T     int    `json:"t"`
	Cmd   string `json:"cmd"`
	To    string `json:"to,omitempty"`
	Order string `json:"order,omitempty"`
}

type Plan struct {
	Instance string               `json:"instance"`
	Routes   map[string][]Command `json:"routes"`
	Powerups []Powerup            `json:"powerups,omitempty"`
}

// BuildPlan emits a go at each arrival time and the action at max(arrival, ready_at). Consecutive
// stops at the same node skip the zero-length go. Every driver gets a key, unused ones an empty
// route, and affordable cocktails are added when power-ups are enabled.
func (p *Problem) BuildPlan(sol Solution) Plan {
	_, buys := p.Final(sol)
	plan := Plan{Instance: p.World.Instance, Routes: map[string][]Command{}, Powerups: buys}
	for d, v := range p.Drivers {
		stops := sol.Routes[d]
		r := p.Simulate(d, stops)
		cmds := []Command{}
		node := v.Start
		for i, s := range stops {
			if dest := p.dest(s); dest != node {
				cmds = append(cmds, Command{T: r.Arrive[i], Cmd: "go", To: p.World.Nodes[dest].ID})
				node = dest
			}
			cmd := "pickup"
			if s.Kind == Drop {
				cmd = "dropoff"
			}
			cmds = append(cmds, Command{T: r.Action[i], Cmd: cmd, Order: p.World.Orders[s.Order].ID})
		}
		plan.Routes[v.ID] = cmds
	}
	return plan
}

func WritePlan(path string, plan Plan) error {
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func ReadPlan(path string) (Plan, error) {
	var plan Plan
	data, err := os.ReadFile(path)
	if err != nil {
		return plan, err
	}
	return plan, json.Unmarshal(data, &plan)
}

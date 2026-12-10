package rush

import (
	"encoding/json"
	"fmt"
	"os"
)

type Class struct {
	Speed            float64
	Capacity         int
	IgnoreCongestion bool
	Forbidden        string
}

var Classes = map[string]Class{
	"speedster": {Speed: 2, Capacity: 4},
	"disguiser": {Speed: 1, Capacity: 2, IgnoreCongestion: true, Forbidden: "exposed"},
	"hauler":    {Speed: 1.5, Capacity: 8, Forbidden: "narrow"},
}

type Node struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type Edge struct {
	A          string   `json:"a"`
	B          string   `json:"b"`
	Length     int      `json:"length"`
	Congestion float64  `json:"congestion"`
	Tags       []string `json:"tags"`
}

type Driver struct {
	ID    string `json:"id"`
	Class string `json:"class"`
	Start string `json:"start"`
}

type Order struct {
	ID       string `json:"id"`
	Target   string `json:"target"`
	Fence    string `json:"fence"`
	ReadyAt  int    `json:"ready_at"`
	Deadline int    `json:"deadline"`
}

type World struct {
	Instance        string   `json:"instance"`
	ShiftEnd        int      `json:"shift_end"`
	Coins           int      `json:"coins"`
	PowerupsEnabled bool     `json:"powerups_enabled"`
	Nodes           []Node   `json:"nodes"`
	Edges           []Edge   `json:"edges"`
	Drivers         []Driver `json:"drivers"`
	Orders          []Order  `json:"orders"`
}

type Vehicle struct {
	ID    string
	Class Class
	Start int
	Dist  [][]int
}

// Problem is the world with node IDs resolved to indexes and per-class travel times precomputed.
type Problem struct {
	World   *World
	Index   map[string]int
	Drivers []Vehicle
	Target  []int
	Fence   []int
}

func LoadWorld(path string) (*World, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var w World
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &w, nil
}

func NewProblem(w *World) (*Problem, error) {
	idx := make(map[string]int, len(w.Nodes))
	for i, n := range w.Nodes {
		idx[n.ID] = i
	}
	lookup := func(id, what string) (int, error) {
		i, ok := idx[id]
		if !ok {
			return 0, fmt.Errorf("%s references unknown node %q", what, id)
		}
		return i, nil
	}
	for _, e := range w.Edges {
		if _, err := lookup(e.A, "edge"); err != nil {
			return nil, err
		}
		if _, err := lookup(e.B, "edge"); err != nil {
			return nil, err
		}
	}
	p := &Problem{World: w, Index: idx}
	dists := map[string][][]int{}
	for _, d := range w.Drivers {
		c, ok := Classes[d.Class]
		if !ok {
			return nil, fmt.Errorf("driver %s has unknown class %q", d.ID, d.Class)
		}
		start, err := lookup(d.Start, d.ID)
		if err != nil {
			return nil, err
		}
		if dists[d.Class] == nil {
			dists[d.Class] = Distances(w, idx, c)
		}
		p.Drivers = append(p.Drivers, Vehicle{ID: d.ID, Class: c, Start: start, Dist: dists[d.Class]})
	}
	for _, o := range w.Orders {
		t, err := lookup(o.Target, o.ID)
		if err != nil {
			return nil, err
		}
		f, err := lookup(o.Fence, o.ID)
		if err != nil {
			return nil, err
		}
		p.Target = append(p.Target, t)
		p.Fence = append(p.Fence, f)
	}
	return p, nil
}

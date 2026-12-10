package main

import (
	"flag"
	"fmt"
	"log"

	rush "github.com/am-miracle/system-design-lab/saloon-rush"
)

func main() {
	worldPath := flag.String("world", "world-tier-1.json", "world file")
	out := flag.String("out", "", "plan output file (default plan-<instance>.json)")
	seed := flag.Uint64("seed", 1, "seed of the first run; run i uses seed+i")
	runs := flag.Int("runs", 16, "independent annealing runs")
	iters := flag.Int("iters", 1_000_000, "iterations per run")
	t0 := flag.Float64("t0", 50, "start temperature")
	tEnd := flag.Float64("tend", 0.1, "end temperature")
	flag.Parse()
	log.SetFlags(0)

	w, err := rush.LoadWorld(*worldPath)
	if err != nil {
		log.Fatal(err)
	}
	p, err := rush.NewProblem(w)
	if err != nil {
		log.Fatal(err)
	}
	if *out == "" {
		*out = "plan-" + w.Instance + ".json"
	}

	g := p.Evaluate(p.Greedy())
	fmt.Printf("greedy: %d points, %d travel min\n", g.Score, g.Travel)

	sol, r, best := p.Solve(*runs, rush.AnnealConfig{Iters: *iters, T0: *t0, TEnd: *tEnd, Seed: *seed})
	fmt.Printf("anneal: %d points, %d travel min, %d/%d orders (seed %d)\n", r.Score, r.Travel, len(w.Orders)-len(sol.Unassigned), len(w.Orders), best)
	for d, v := range p.Drivers {
		dr := p.Simulate(d, sol.Routes[d])
		fmt.Printf("  %-12s %2d orders %5d points %4d min\n", v.ID, len(sol.Routes[d])/2, dr.Score, dr.Travel)
	}

	plan := p.BuildPlan(sol)
	rep := rush.Validate(p, plan)
	if w.PowerupsEnabled {
		fmt.Printf("power-ups: %d cactus cocktails, %d coins left\n", rep.Powerups, rep.Coins)
	}
	if len(rep.Errors) > 0 || len(rep.Skipped) > 0 || rep.Score != r.Score || rep.Travel != r.Travel {
		log.Fatalf("validator disagrees: %+v", rep)
	}
	if err := rush.WritePlan(*out, plan); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", *out)
}

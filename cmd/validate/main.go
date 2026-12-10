package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	rush "github.com/am-miracle/system-design-lab/saloon-rush"
)

func main() {
	worldPath := flag.String("world", "world-tier-1.json", "world file")
	planPath := flag.String("plan", "", "plan to grade (default plan-<instance>.json)")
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
	if *planPath == "" {
		*planPath = "plan-" + w.Instance + ".json"
	}
	plan, err := rush.ReadPlan(*planPath)
	if err != nil {
		log.Fatal(err)
	}

	rep := rush.Validate(p, plan)
	fmt.Printf("score %d | delivered %d/%d (%d late) | travel %d min\n", rep.Score, rep.Delivered, len(w.Orders), rep.Late, rep.Travel)
	if w.PowerupsEnabled || len(plan.Powerups) > 0 {
		fmt.Printf("power-ups applied %d | coins left %d\n", rep.Powerups, rep.Coins)
	}
	for _, e := range rep.Errors {
		fmt.Println("error:", e)
	}
	for _, s := range rep.Skipped {
		fmt.Println("skipped:", s)
	}
	if len(rep.Errors) > 0 {
		os.Exit(1)
	}
}

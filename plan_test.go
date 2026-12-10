package rush

import (
	"path/filepath"
	"strings"
	"testing"
)

func samplePlan(cmds ...Command) Plan {
	return Plan{Instance: "tier1-sample", Routes: map[string][]Command{"speedster-1": cmds}}
}

func TestValidateSamplePlan(t *testing.T) {
	p := sampleProblem(t, 120, Order{ID: "O1", Target: "T1", Fence: "F1", ReadyAt: 5, Deadline: 20})
	rep := Validate(p, samplePlan(
		Command{T: 5, Cmd: "go", To: "T1"},
		Command{T: 5, Cmd: "pickup", Order: "O1"},
		Command{T: 10, Cmd: "go", To: "F1"},
		Command{T: 10, Cmd: "dropoff", Order: "O1"},
	))
	if rep.Score != 100 || rep.Travel != 10 || len(rep.Errors) != 0 {
		t.Fatalf("got %+v", rep)
	}
}

func TestValidateStopsRouteAtFirstInvalidCommand(t *testing.T) {
	p := sampleProblem(t, 120,
		Order{ID: "O1", Target: "T1", Fence: "T1", ReadyAt: 0, Deadline: 20},
		Order{ID: "O2", Target: "T1", Fence: "F1", ReadyAt: 0, Deadline: 20},
	)
	rep := Validate(p, samplePlan(
		Command{T: 5, Cmd: "go", To: "T1"},
		Command{T: 5, Cmd: "pickup", Order: "O1"},
		Command{T: 5, Cmd: "pickup", Order: "O2"},
		Command{T: 5, Cmd: "dropoff", Order: "O1"},
		Command{T: 9, Cmd: "go", To: "F1"},
		Command{T: 10, Cmd: "dropoff", Order: "O2"},
	))
	if rep.Score != 100 || rep.Delivered != 1 || len(rep.Errors) != 1 {
		t.Fatalf("got %+v", rep)
	}
}

func TestValidateRejects(t *testing.T) {
	p := sampleProblem(t, 120, Order{ID: "O1", Target: "T1", Fence: "F1", ReadyAt: 8, Deadline: 20})
	cases := map[string][]Command{
		"pickup before ready_at": {{T: 5, Cmd: "go", To: "T1"}, {T: 7, Cmd: "pickup", Order: "O1"}},
		"pickup away from table": {{T: 8, Cmd: "pickup", Order: "O1"}},
		"time goes backwards":    {{T: 5, Cmd: "go", To: "T1"}, {T: 4, Cmd: "go", To: "T1"}},
		"after shift_end":        {{T: 121, Cmd: "go", To: "T1"}},
		"unknown node":           {{T: 5, Cmd: "go", To: "Z9"}},
		"unknown order":          {{T: 5, Cmd: "go", To: "T1"}, {T: 8, Cmd: "pickup", Order: "O9"}},
	}
	for name, cmds := range cases {
		if rep := Validate(p, samplePlan(cmds...)); len(rep.Errors) != 1 {
			t.Errorf("%s: got %+v", name, rep)
		}
	}
	if rep := Validate(p, Plan{Instance: "other"}); len(rep.Errors) != 1 {
		t.Errorf("wrong instance: got %+v", rep)
	}
}

func TestValidateContestedBagGoesToEarliestLift(t *testing.T) {
	p := sampleProblem(t, 120, Order{ID: "O1", Target: "T1", Fence: "F1", ReadyAt: 0, Deadline: 20})
	p.World.Drivers = append(p.World.Drivers, Driver{ID: "speedster-2", Class: "speedster", Start: "S0"})
	p, err := NewProblem(p.World)
	if err != nil {
		t.Fatal(err)
	}
	rep := Validate(p, Plan{Instance: "tier1-sample", Routes: map[string][]Command{
		"speedster-1": {{T: 9, Cmd: "go", To: "T1"}, {T: 9, Cmd: "pickup", Order: "O1"}},
		"speedster-2": {{T: 5, Cmd: "go", To: "T1"}, {T: 6, Cmd: "pickup", Order: "O1"}, {T: 11, Cmd: "go", To: "F1"}, {T: 11, Cmd: "dropoff", Order: "O1"}},
	}})
	if rep.Score != 100 || len(rep.Errors) != 1 || !strings.Contains(rep.Errors[0], "speedster-1[1]") {
		t.Fatalf("got %+v", rep)
	}
}

func TestValidateUsesDriverClassDistances(t *testing.T) {
	p := sampleProblem(t, 120, Order{ID: "O1", Target: "T1", Fence: "F1"})
	p.World.Drivers = append(p.World.Drivers, Driver{ID: "disguiser-1", Class: "disguiser", Start: "S0"})
	p, err := NewProblem(p.World)
	if err != nil {
		t.Fatal(err)
	}
	rep := Validate(p, Plan{Instance: "tier1-sample", Routes: map[string][]Command{
		"disguiser-1": {{T: 5, Cmd: "go", To: "T1"}},
	}})
	if len(rep.Errors) != 1 || !strings.Contains(rep.Errors[0], "takes 10 min") {
		t.Fatalf("disguiser walks at speed 1: got %+v", rep)
	}
	if rep := Validate(p, Plan{Instance: "tier1-sample", Routes: map[string][]Command{"ghost": {}}}); len(rep.Errors) != 1 {
		t.Fatalf("unknown driver: got %+v", rep)
	}
}

func TestBuiltPlanAgreesWithSimulator(t *testing.T) {
	for _, p := range []*Problem{loadTier1(t), loadTier2(t), loadTier3(t)} {
		sol, r := p.Anneal(p.Greedy(), AnnealConfig{Iters: 100_000, T0: 50, TEnd: 0.1, Seed: 7, Lambda: 0.2})
		plan := p.BuildPlan(sol)
		if plan.Instance != p.World.Instance || len(plan.Routes) != len(p.Drivers) {
			t.Fatalf("bad header: instance %q, %d routes", plan.Instance, len(plan.Routes))
		}
		for id, cmds := range plan.Routes {
			prev := 0
			for i, c := range cmds {
				if c.T < prev || c.T > p.World.ShiftEnd {
					t.Fatalf("%s command %d t=%d out of order", id, i, c.T)
				}
				prev = c.T
			}
		}
		path := filepath.Join(t.TempDir(), "plan.json")
		if err := WritePlan(path, plan); err != nil {
			t.Fatal(err)
		}
		read, err := ReadPlan(path)
		if err != nil {
			t.Fatal(err)
		}
		rep := Validate(p, read)
		if len(rep.Errors) != 0 || len(rep.Skipped) != 0 || rep.Score != r.Score || rep.Travel != r.Travel {
			t.Fatalf("%s: validator %+v, simulator %d points %d min", p.World.Instance, rep, r.Score, r.Travel)
		}
	}
}

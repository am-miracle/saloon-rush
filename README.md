# Saloon Rush

Saloon Rush is a Go solver and validator for pickup-and-delivery routing. Given a JSON world with a road network, drivers, and orders, the solver assigns orders to drivers and produces a timed route for each driver.

The solver builds an initial plan with greedy insertion, then searches for better routes using simulated annealing. The simulator accounts for driver capacity, road restrictions, order ready times and deadlines, and the end of the shift. The plan can include cactus cocktail purchases in worlds that enable power-ups.

## Quick start

Run these commands from the repository root with Go 1.26.5 or later.

```sh
go run ./cmd/solve -world world-tier-1.json -out /tmp/saloon-rush-plan.json -runs 2 -iters 10000
go run ./cmd/validate -world world-tier-1.json -plan /tmp/saloon-rush-plan.json
```

The solver prints the greedy baseline and the best result it found, then checks the plan before writing it. The validator reports score, deliveries, late orders, and travel time. It also reports any errors, skipped commands, and power-up usage where applicable.

The quick-start example uses a shorter search. By default, the solver runs 16 searches with 1,000,000 iterations each. Use `-seed` to set the starting seed and `go run ./cmd/solve -help` to see all options. Both commands default to `world-tier-1.json` and use `plan-<instance>.json` when the plan path is omitted.

## Bundled examples

| World | Plan |
| --- | --- |
| `world-tier-1.json` | `plan.json` |
| `world-tier-2.json` | `plan-tier2-01.json` |
| `world-tier-3.json` | `plan-tier3-05.json` |

Pass the matching world and plan explicitly to the validator. For example, `go run ./cmd/validate -world world-tier-1.json -plan plan.json` checks the bundled tier 1 plan.

## Tests

```sh
go test ./...
```

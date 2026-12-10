package rush

import (
	"math"
	"slices"
)

const Unreachable = math.MaxInt32

// EdgeCost rounds per edge; the epsilon stops float noise (3.0000000001) from rounding up a whole
// minute. ok is false when the class may not use the edge.
func EdgeCost(e Edge, c Class) (cost int, ok bool) {
	if c.Forbidden != "" && slices.Contains(e.Tags, c.Forbidden) {
		return 0, false
	}
	congestion := e.Congestion
	if c.IgnoreCongestion {
		congestion = 1
	}
	return int(math.Ceil(float64(e.Length)*congestion/c.Speed - 1e-9)), true
}

func Distances(w *World, idx map[string]int, c Class) [][]int {
	n := len(w.Nodes)
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, n)
		for j := range dist[i] {
			if i != j {
				dist[i][j] = Unreachable
			}
		}
	}
	for _, e := range w.Edges {
		a, b := idx[e.A], idx[e.B]
		if cost, ok := EdgeCost(e, c); ok && cost < dist[a][b] {
			dist[a][b], dist[b][a] = cost, cost
		}
	}
	for k := range n {
		for i := range n {
			if dist[i][k] == Unreachable {
				continue
			}
			for j := range n {
				if dist[k][j] != Unreachable && dist[i][k]+dist[k][j] < dist[i][j] {
					dist[i][j] = dist[i][k] + dist[k][j]
				}
			}
		}
	}
	return dist
}

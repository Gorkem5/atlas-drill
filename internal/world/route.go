package world

import "container/heap"

type node struct {
	p    Point
	cost int
}

type pq []node

func (q pq) Len() int            { return len(q) }
func (q pq) Less(i, j int) bool  { return q[i].cost < q[j].cost }
func (q pq) Swap(i, j int)       { q[i], q[j] = q[j], q[i] }
func (q *pq) Push(x interface{}) { *q = append(*q, x.(node)) }
func (q *pq) Pop() interface{} {
	old := *q
	n := len(old)
	x := old[n-1]
	*q = old[:n-1]
	return x
}

var steps = [4]Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

// Route finds the cheapest walk from a to b moving north/south/east/west.
// The cost is the sum of the terrain cost of every cell you step INTO, so the
// start cell is free. ok is false when there's no way through.
func (w *World) Route(a, b Point) (cost int, path []Point, ok bool) {
	if !w.InBounds(a) || !w.InBounds(b) {
		return 0, nil, false
	}
	const inf = int(^uint(0) >> 1)
	dist := make(map[Point]int)
	prev := make(map[Point]Point)
	dist[a] = 0

	q := &pq{{a, 0}}
	for q.Len() > 0 {
		cur := heap.Pop(q).(node)
		if d, seen := dist[cur.p]; seen && cur.cost > d {
			continue // stale entry
		}
		if cur.p == b {
			break
		}
		for _, s := range steps {
			next := Point{cur.p.Col + s.Col, cur.p.Row + s.Row}
			if !w.InBounds(next) {
				continue
			}
			c := w.TerrainAt(next).Cost
			if c == Impassable {
				continue
			}
			nd := cur.cost + c
			if old, seen := dist[next]; seen && old <= nd {
				continue
			}
			dist[next] = nd
			prev[next] = cur.p
			heap.Push(q, node{next, nd})
		}
	}

	total, found := dist[b]
	if !found {
		return inf, nil, false
	}
	// walk back from b
	for p := b; p != a; p = prev[p] {
		path = append(path, p)
	}
	path = append(path, a)
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return total, path, true
}

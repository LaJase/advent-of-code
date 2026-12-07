package graph

func (g Graph) BFS(start int) []int {
	if !g.HasNode(start) {
		return nil
	}

	visited := map[int]bool{
		start: true,
	}

	queue := []int{start}
	order := make([]int, 0, g.Order())

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		order = append(order, current)

		for neighbor := range g[current] {
			if visited[neighbor] {
				continue
			}

			visited[neighbor] = true
			queue = append(queue, neighbor)
		}
	}

	return order
}

// DistancesFrom returns the shortest distance from start to every reachable node.
func (g Graph) DistancesFrom(start int) map[int]int {
	if !g.HasNode(start) {
		return nil
	}

	distances := map[int]int{
		start: 0,
	}

	queue := []int{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for neighbor := range g[current] {
			if _, visited := distances[neighbor]; visited {
				continue
			}

			distances[neighbor] = distances[current] + 1
			queue = append(queue, neighbor)
		}
	}

	return distances
}

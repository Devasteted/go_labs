//Find if Path Exists in Graph
//There is a bi-directional graph with n vertices, where each vertex is labeled from 0 to n - 1 (inclusive).
//The edges in the graph are represented as a 2D integer array edges, where each edges[i] = [ui, vi]
//denotes a bi-directional edge between vertex ui and vertex vi.
//Every vertex pair is connected by at most one edge, and no vertex has an edge to itself.
//You want to determine if there is a valid path that exists from vertex source to vertex destination.
//Given edges and the integers n, source, and destination, return true if there is a valid path from
//source to destination, or false otherwise.

func validPath(n int, edges [][]int, source int, destination int) bool {
	// Для каждой вершины храним список её соседей.
	graph := make([][]int, n)

	for _, edge := range edges {
		a := edge[0]
		b := edge[1]

		// Ребро двустороннее, поэтому добавляем обе связи.
		graph[a] = append(graph[a], b)
		graph[b] = append(graph[b], a)
	}

	// visited[v] показывает, посещали ли мы вершину v.
	visited := make([]bool, n)

	// Объявляем переменную заранее, чтобы функция могла вызвать себя.
	var dfs func(int) bool

	dfs = func(vertex int) bool {
		// Если дошли до цели, путь найден.
		if vertex == destination {
			return true
		}

		visited[vertex] = true

		// Проверяем всех соседей текущей вершины.
		for _, neighbor := range graph[vertex] {
			if !visited[neighbor] && dfs(neighbor) {
				return true
			}
		}

		// Ни один путь из этой вершины не привёл к цели.
		return false
	}

	return dfs(source)
}
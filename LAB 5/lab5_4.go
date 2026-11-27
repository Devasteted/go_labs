// Maximum Depth of Binary Tree
// Given the root of a binary tree, return its maximum depth.
// A binary tree's maximum depth is the number of nodes along
// the longest path from the root node down to the farthest leaf node.

func maxDepth(root *TreeNode) int {
	// Если узла нет, глубина равна нулю.
	if root == nil {
		return 0
	}

	// Рекурсивно находим глубину обоих поддеревьев.
	leftDepth := maxDepth(root.Left)
	rightDepth := maxDepth(root.Right)

	// Выбираем большую глубину и прибавляем текущий узел.
	if leftDepth > rightDepth {
		return leftDepth + 1
	}

	return rightDepth + 1
}

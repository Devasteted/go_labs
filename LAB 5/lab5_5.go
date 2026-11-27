//Invert Binary Tree.
//Given the root of a binary tree, invert the tree, and return its root.

func invertTree(root *TreeNode) *TreeNode {
	// Базовый случай: пустое дерево отражать не нужно.
	if root == nil {
		return nil
	}

	// Меняем местами левого и правого потомка.
	root.Left, root.Right = root.Right, root.Left

	// Отражаем левое и правое поддеревья.
	invertTree(root.Left)
	invertTree(root.Right)

	// Возвращаем корень изменённого дерева.
	return root
}

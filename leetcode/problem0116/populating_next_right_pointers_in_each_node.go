package problem0116

// Definition for a Node.
type Node struct {
	Val   int
	Left  *Node
	Right *Node
	Next  *Node
}

func connect(root *Node) *Node {
	if root == nil {
		return root
	}
	queue := []*Node{root}
	for len(queue) > 0 {
		var nextQueue []*Node
		for i := 0; i < len(queue)-1; i++ {
			queue[i].Next = queue[i+1]
			if queue[i].Left != nil {
				nextQueue = append(nextQueue, queue[i].Left)
			}
			if queue[i].Right != nil {
				nextQueue = append(nextQueue, queue[i].Right)
			}
		}
		if queue[len(queue)-1].Left != nil {
			nextQueue = append(nextQueue, queue[len(queue)-1].Left)
		}
		if queue[len(queue)-1].Right != nil {
			nextQueue = append(nextQueue, queue[len(queue)-1].Right)
		}
		queue = nextQueue
	}
	return root
}

func connect_use_established_next(root *Node) *Node {
	if root == nil {
		return root
	}
	for leftmost := root; leftmost.Left != nil; leftmost = leftmost.Left {
		for node := leftmost; node != nil; node = node.Next {
			node.Left.Next = node.Right
			if node.Next != nil {
				node.Right.Next = node.Next.Left
			}
		}
	}
	return root
}

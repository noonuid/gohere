package problem0116

import (
	"reflect"
	"testing"
)

var null = -1 << 63

func intsToTree(nums []int) *Node {
	if len(nums) == 0 {
		return nil
	}

	root := &Node{Val: nums[0]}
	queue := []*Node{root}

	for i := 1; i < len(nums); {
		node := queue[0]
		queue = queue[1:]

		if nums[i] != null {
			node.Left = &Node{Val: nums[i]}
			queue = append(queue, node.Left)
		}
		i++

		if i < len(nums) {
			if nums[i] != null {
				node.Right = &Node{Val: nums[i]}
				queue = append(queue, node.Right)
			}
			i++
		}
	}

	return root
}

func levelOrderTraversalByNext(root *Node) []int {
	result := []int{}
	if root == nil {
		return result
	}

	for levelStart := root; levelStart != nil; levelStart = levelStart.Left {
		for node := levelStart; node != nil; node = node.Next {
			result = append(result, node.Val)
		}
		result = append(result, null)
	}
	return result
}

func test(t *testing.T, fn func(root *Node) *Node) {
	testCases := []struct {
		root *Node
		want []int
	}{
		{
			root: intsToTree([]int{1, 2, 3, 4, 5, 6, 7}),
			want: []int{1, null, 2, 3, null, 4, 5, 6, 7, null},
		},
		{
			root: intsToTree([]int{}),
			want: []int{},
		},
	}

	for caseIndex, testCase := range testCases {
		got := levelOrderTraversalByNext(fn(testCase.root))

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestConnect(t *testing.T) {
	test(t, connect)
}

func TestConnect_use_established_next(t *testing.T) {
	test(t, connect_use_established_next)
}

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func insertGreatestCommonDivisors(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	gcd := func(a, b int) int {
		for b != 0 {
			a, b = b, a%b
		}
		return a
	}

	current := head

	for current != nil && current.Next != nil {
		newNode := ListNode{Val: gcd(current.Val, current.Next.Val)}
		newNode.Next = current.Next
		current.Next = &newNode
		current = newNode.Next
	}
	return head
}

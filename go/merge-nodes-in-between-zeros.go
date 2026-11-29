func mergeNodes(head *ListNode) *ListNode {
	curr := head
	dummy := head
	sum := 0
	for head != nil {
		if head.Val == 0 && sum != 0 {
			curr.Next.Val = sum
			curr = curr.Next
			sum = 0
		}
		sum += head.Val
		head = head.Next
	}
	curr.Next = nil
	return dummy.Next
}

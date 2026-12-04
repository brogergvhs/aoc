package main

func task2(input string) int {
	ids := byCount(input)
	n := len(ids)

	return ids[n-1] * ids[n-2] * ids[n-3]
}

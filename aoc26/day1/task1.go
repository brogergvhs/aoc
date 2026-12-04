package main

func task1(input string) int {
	ids := byCount(input)
	return ids[0] * ids[1] * ids[2]
}

package main

func VarAdd(a ...int) int {
	total := 0
	for i := range a {
		total += a[i]
	}
	return total
}

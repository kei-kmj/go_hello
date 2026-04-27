package main

import "fmt"

func main() {
	n := make([]int, 26)
	for i := range n {
		_, _ = fmt.Scan(&n[i])
	}
	fmt.Println(n)

	var keys string
	_, _ = fmt.Scan(&keys)

	counts := make([]int, 26)
	result := ""

	for _, c := range keys {
		idx := int(c - 'a')
		if counts[idx] < n[idx] {
			result += string(c)
		}
		counts[idx]++

	}
	fmt.Println(result)
}

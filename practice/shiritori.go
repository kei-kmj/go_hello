package practice

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func shiritori() {
	// まずは1行めを取得
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	// 残りの行を取得
	s := make([]string, n)
	for i := 0; i < n; i++ {
		scanner.Scan()
		s[i] = scanner.Text()
	}

	found := false
	for i := 0; i < n-1; i++ {
		if s[i][len(s[i])-1] != s[i+1][0] {
			fmt.Printf("%c %c\n", s[i][len(s[i])-1], s[i+1][0])
			found = true
			break
		}
	}
	if !found {
		fmt.Println("Yes")
	}
}

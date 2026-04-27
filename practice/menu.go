package practice

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func menu() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	a := scanner.Text()
	scanner.Scan()
	scanner.Scan()
	words := strings.Fields(scanner.Text())

	for _, w := range words {
		if w == a {
			fmt.Println("Yes")
			return
		}
	}

	fmt.Println("No")
}

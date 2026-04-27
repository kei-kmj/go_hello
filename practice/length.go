package practice

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	scanner.Scan()
	//
	words := strings.Fields(scanner.Text())

	// max と min を求める
	maxLen, minLen := len(words[0]), len(words[0])
	for _, word := range words[1:] {
		n := len(word)
		if n > maxLen {
			maxLen = n
		}
		if n < minLen {
			minLen = n
		}
	}
	fmt.Println(maxLen - minLen)
}

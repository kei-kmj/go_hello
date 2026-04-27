package practice

import "fmt"

func shortenString() {
	var first, second string

	// fmt.Scan は空白・改行のどちらでも区切り文字として扱う
	// _, _ = で戻り値を明示的に無視(Unhandled error 警告を消す)
	// fmt.Scan()の戻り値は(n int, err error)
	_, _ = fmt.Scan(&first, &second)

	// UTF-8を解釈しながら1文字単位のスライスにする
	f := []rune(first)
	s := []rune(second)

	// %c は rune を文字として表示する書式指定子
	fmt.Printf("%c%c\n", f[0], s[0])
}

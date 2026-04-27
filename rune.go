package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	// := : 変数宣言 & 代入
	// %v : 値をデフォルト書式で表示
	// %T : Pythonの type() 型を表示する
	r := 'A'
	s := "A"
	fmt.Printf("r = %v (型: %T)\n", r, s) // r = 65 (型: string)
	fmt.Printf("s = %v (型: %T)\n", s, r) // s = A (型: int32)

	// go の 書式指定子 プレースホルダー
	fmt.Printf("r = %v (型: %T)\n", r, r) // r = 65 (型: int32)
	fmt.Printf("s = %v (型: %T)\n", s, s) // s = A (型: string)

	s1 := "A"
	s2 := "あ"
	s3 := "あいう"

	fmt.Printf("len(%q) = %d\n", s1, len(s1)) // 1 ASCII 文字、UTF-8 で 1 バイト
	fmt.Printf("len(%q) = %d\n", s2, len(s2)) // 3 UTF-8 で 3 バイト
	fmt.Printf("len(%q) = %d\n", s3, len(s3)) // 9

	fmt.Printf("[]byte = %v\n", []byte(s1))
	fmt.Printf("[]byte = %v\n", []byte(s2))

	fmt.Printf("% x\n", s1)
	fmt.Printf("% x\n", s2)

	fmt.Printf("%q: len=%d, runes=%d\n", s1, len(s1), len([]rune(s1))) // これは文字数
	fmt.Printf("%q: len=%d, runes=%d\n", s2, len(s2), len([]rune(s2)))
	// stringを内部的に stringtoslicerune でスライスして数える
	// stringはイミュータブルruneは mutable
	fmt.Printf("%q: len=%d, runes=%d\n", s3, len(s3), len([]rune(s3)))

	ru, size := utf8.DecodeRuneInString(s3) // func DecodeRuneInString(s string) (r rune, size int)
	fmt.Printf("rune = %c, size = %d\n", ru, size)
	fmt.Printf("%c", ru)
	fmt.Printf("\n")

	runes := []rune("hello")
	runes[0] = 'H'
	st := string(runes)
	fmt.Println(st) // "Hello"
}

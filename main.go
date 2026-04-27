package main

import "fmt"

// type: 新しい型「Age」を宣言(既存の int をベースにした別型)
type Age int

// type: 構造体型「User」を宣言
type User struct {
	Name string
	Age  Age
}

func main() {
	// var: 変数の宣言
	// int は Go が事前宣言済みなので、type なしでそのまま使える
	var x int = 42
	var s string = "hello"

	// var: 自作の型を使うには、先に type で宣言しておく必要がある
	var a Age = 30
	var u User = User{Name: "Alice", Age: 25}

	fmt.Println(x, s, a, u)
	// 出力: 42 hello 30 {Alice 25}
}

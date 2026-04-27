package main

import (
	"fmt"
	"math"
)

func square() {
	// math パッケージはほとんどfloat
	// int でできるのは
	// + - * / %        四則演算と剰余
	//++ --             インクリメント(文)
	//& | ^ << >> &^    ビット演算
	//== != < > <= >=   比較
	//= += -= *= /= %=  代入
	var n float64
	_, _ = fmt.Scan(&n)
	fmt.Println(math.Pow(n, 2))
	// 二乗くらいなら math を使わなくてもok
	// fmt.Println(n * n)
}

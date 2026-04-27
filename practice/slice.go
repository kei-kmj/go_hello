package practice

import (
	"fmt"
	"unsafe"
)

func slice() {

	// 配列
	// 配列の宣言: var x [サイズ]型
	// サイズは型の一部。[3]int と [4]int は別の型。
	// var x = [3]int{1, 2, 3}        // サイズ明示
	// var x = [...]int{1, 2, 3}      // ...でコンパイラがサイズを推論
	// var x = [12]int{1, 5: 4, 6, 10: 100, 15}  // 疎な初期化(実コードで稀)
	// Goには真の多次元配列はない。[3][4]int は「[4]intを要素とする長さ3の配列」。
	// つまり「配列の配列」

	var a = [3]int{1, 2, 3}
	var x = [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(a)
	fmt.Println(x)

	// スライス
	// 内部は3ワードのヘッダ:
	//   - ptr: 基底配列のどこかを指すポインタ
	//   - len: 現在見えている要素数
	//   - cap: 基底配列の終わりまでの要素数
	// append
	// Goの append は組み込み関数で「新しいスライスを返す」
	// x = append(x, 4)
	//   1. cap に余裕があれば、基底配列の len の位置に書き込み、新しいヘッダを返す
	//   2. cap が満杯なら、新しい大きな基底配列を確保してコピーし、新しいヘッダを返す

	// make: スライスを明示的に作る
	m := make([]int, 5)     // → len=5, cap=5、5個のゼロ値で初期化
	n := make([]int, 0, 10) // → len=0, cap=10、空だが内部メモリは10個分確保済み
	l := make([]int, 5, 10) // → len=5, cap=10
	fmt.Println(m, n, l)

	//   make([]int, N)     ← N個のゼロ値で初期化したい時(後でインデックス代入)
	//   make([]int, 0, N)  ← これからN個 append する予定(空からスタート)

	// var s []int (nil) と []int{} (空) は len も cap も 0 で、append/range/len
	// などほぼ全ての操作で同じように動く。Go公式の作法は「nilスライスを優先」。
	// ただし JSON エンコード時に nil は "null"、空は "[]" になるので、
	// APIレスポンスでは []int{} で初期化する派閥もある。
	// https://go.dev/doc/effective_go
	// https://github.com/golang/go/wiki/CodeReviewComments#declaring-empty-slices

	// b := a ヘッダは別物 基底配列は共有
	// b := a[1:3] ヘッダは別物　基底配列は共有
	// b := slice.Clone(a) ヘッダは別物　基底配列も別物

	type SliceHeader struct {
		ptr unsafe.Pointer // ← ポインタはこの中の1つのフィールド
		len int
		cap int
	}

}

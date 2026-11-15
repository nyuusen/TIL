package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("start.")
	// // 配列操作・Map・文字列・Two Pointers
	// fmt.Printf("1. 配列の合計値: answer is %d\n", sum([]int{1, 2, 3, 4, 5}))
	// fmt.Printf("2. 配列の最大値を求める: answer is %d\n", max([]int{3, 8, 2, 10, 5}))
	// fmt.Printf("2. 配列の最大値を求める: answer is %d\n", max([]int{-5, -2, -10}))
	// fmt.Printf("3. 配列内の偶数だけを取り出す: answer is %d\n", filterEven([]int{1, 3, 5}))
	// fmt.Printf("3. 配列内の偶数だけを取り出す: answer is %d\n", filterEven([]int{2, 4, 6}))
	// fmt.Printf("3. 配列内の偶数だけを取り出す: answer is %d\n", filterEven([]int{-2, -1, 0, 1, 2}))
	// fmt.Printf("4. 配列から重複を取り除く: answer is %d\n", unique([]int{1, 2, 2, 3, 1, 4, 3}))
	// nums := []int{1, 2, 3, 4, 5}
	// reverse(nums)
	// fmt.Printf("5. 配列を逆順にする(TwoPointers): answer is %v\n", nums)
	// fmt.Printf("6. ソート済み配列から2つの数を探す(TwoPointers): answer is %t\n", hasTwoSum([]int{1, 2, 4, 6, 8, 9}, 10))
	// fmt.Printf("6. ソート済み配列から2つの数を探す(TwoPointers): answer is %t\n", hasTwoSum([]int{1, 2, 4, 6, 8, 9}, 6))
	// fmt.Printf("6. ソート済み配列から2つの数を探す(TwoPointers): answer is %t\n", hasTwoSum([]int{1, 2, 4, 6, 8, 9}, 4))
	// // string, rune
	// fmt.Printf("7. 文字列が回文か判定する(TwoPointers): answer is %s\n", isPalindrome("level"))
	// fmt.Printf("7. 文字列が回文か判定する(TwoPointers): answer is %s\n", isPalindrome("hello"))
	// fmt.Printf("8. 文字列の文字出現回数をカウントする: answer is %v\n", countChars("banana"))

	// ソート・二分探索

	// 累積和・区間処理

	// Stack・Queue

	// Sliding Window

	// DFS・BFS

	// 動的計画法（DP）

	// 貪欲法・実装問題

	// 連続する部分配列の最大合計(標準入出力)
	partIntMaxSum()

	// 総合演習
	fmt.Println("end.")
}

func partIntMaxSum() int {
	scanner := bufio.NewReader(os.Stdin)
	var n int
	fmt.Fscan(scanner, &n)
	fmt.Printf("input is %d\n", n)
	return 0
}

func countChars(s string) map[rune]int {
	m := make(map[rune]int)
	r := []rune(s)
	for _, v := range r {
		// Mapは存在しないキーを読み取るとゼロ値が返るので存在確認をせずにインクリメントできる
		m[v]++
	}
	return m
}

func isPalindrome(s string) bool {
	r := []rune(s)
	rl := len(r)
	if rl <= 1 {
		return true
	}
	left := 0
	right := rl - 1
	for left < right {
		if r[left] != r[right] {
			return false
		}
		left++
		right--
	}
	return true
}

func hasTwoSum(nums []int, target int) bool {
	left := 0
	right := len(nums) - 1
	for right > left {
		sum := nums[left] + nums[right]
		if sum == target {
			return true
		}
		if sum < target {
			left++
		} else {
			right--
		}
		continue // 不要
	}
	return false
}

func reverse(nums []int) {
	left := 0
	right := len(nums) - 1
	for right > left {
		nums[left], nums[right] = nums[right], nums[left]
		left++
		right--
	}
}

func unique(nums []int) []int {
	ret := []int{}
	if len(nums) == 0 {
		return ret
	}

	m := make(map[int]struct{})
	for _, v := range nums {
		if _, ok := m[v]; !ok {
			m[v] = struct{}{}
			// 順番を維持するためここでappendする(Mapはあくまで重複排除の役割)
			ret = append(ret, v)
		}
	}
	return ret
}

func filterEven(nums []int) []int {
	evens := []int{}
	for _, v := range nums {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	return evens
}

func max(nums []int) int {
	result := nums[0]
	for _, v := range nums {
		if v > result {
			result = v
		}
	}
	return result
}

func sum(nums []int) int {
	n := 0
	for _, v := range nums {
		n += v
	}
	return n
}

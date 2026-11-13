package main

import (
	"fmt"
)

func main() {
	fmt.Println("start.")

	fmt.Printf("1. 配列の合計値: answer is %d\n", sum([]int{1, 2, 3, 4, 5}))
	fmt.Printf("2. 配列の最大値を求める: answer is %d\n", max([]int{3, 8, 2, 10, 5}))
	fmt.Printf("2. 配列の最大値を求める: answer is %d\n", max([]int{-5, -2, -10}))
	fmt.Printf("3. 配列内の偶数だけを取り出す: answer is %d\n", filterEven([]int{1, 3, 5}))
	fmt.Printf("3. 配列内の偶数だけを取り出す: answer is %d\n", filterEven([]int{2, 4, 6}))
	fmt.Printf("3. 配列内の偶数だけを取り出す: answer is %d\n", filterEven([]int{-2, -1, 0, 1, 2}))
	fmt.Printf("4. 配列から重複を取り除く: answer is %d\n", unique([]int{1, 2, 2, 3, 1, 4, 3}))

	fmt.Println("end.")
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

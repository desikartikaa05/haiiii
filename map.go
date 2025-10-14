package main

import "fmt"

func Map(nums []int, f func(int) int) []int {
    res := make([]int, len(nums))
    for i, v := range nums {
        res[i] = f(v) 
    }
    return res
}

func main() {
    angka := []int{1, 2, 3, 4}
    hasil := Map(angka, func(x int) int { return x * 2 })
    fmt.Println(hasil) 
}

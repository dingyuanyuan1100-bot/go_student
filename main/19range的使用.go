package main

import "fmt"

var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}

// 遍历切片
func main() {
	//map[key值类型]value值类型
	map1 := make(map[int]int)
	//数组或切片便利
	for i, v := range pow {
		fmt.Printf("2**%d = %d\n", i, v)
	}
	//只遍历value
	for _, value := range pow {
		fmt.Printf("%d\n", value)
	}
	//只遍历key
	for key := range pow {
		fmt.Printf("%d\n", pow[key])
	}

	//映射map
	map1[1] = 1.0
	map1[2] = 2.0
	map1[3] = 3.0
	map1[4] = 4.0
	for i, v := range map1 {
		fmt.Printf("2**%d = %d\n", i, v)
	}
	//只遍历value
	for _, value := range map1 {
		fmt.Printf("%d\n", value)
	}
	//只遍历key
	for key := range map1 {
		fmt.Printf("%d\n", pow[key])
	}
}

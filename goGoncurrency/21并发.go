package goGoncurrency

import (
	"fmt"
	"time"
)

func GoroutineGo() {
	//定义奇函数
	printOdd := func() {
		for i := 1; i <= 10; i += 2 {
			fmt.Println(i)
			time.Sleep(100 * time.Millisecond)
		}
	}
	//定义偶函数
	printEven := func() {
		for i := 2; i <= 10; i += 2 {
			fmt.Println(i)
			time.Sleep(100 * time.Millisecond)
		}
	}
	go printOdd()
	go printEven()
}

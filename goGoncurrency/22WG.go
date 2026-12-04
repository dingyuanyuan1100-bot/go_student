package goGoncurrency

import (
	"fmt"
	"sync"
	"time"
)

func GoroutineGo2() {
	//初始化WaitGroup
	wg := sync.WaitGroup{}
	//定义奇函数
	printOdd := func() {
		defer wg.Done() //函数退出时，计数器-1
		for i := 1; i <= 100; i += 2 {
			fmt.Println(i)
			time.Sleep(100 * time.Millisecond)
		}
	}
	//定义偶函数
	printEven := func() {
		defer wg.Done()
		for i := 2; i <= 100; i += 2 {
			fmt.Println(i)
			time.Sleep(100 * time.Millisecond)
		}
	}
	wg.Add(2)
	go printOdd()
	go printEven()
	wg.Wait()
}

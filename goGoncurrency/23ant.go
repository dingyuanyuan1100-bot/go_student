package goGoncurrency

import (
	"log"
	"runtime"

	"github.com/panjf2000/ants/v2"
)

func Goroutines3() {
	size := runtime.GOMAXPROCS(0)
	pool, err := ants.NewPool(size)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Release()
	for {
		err = pool.Submit(func() {
			println("打印结果\v", runtime.NumGoroutine())
		})
		if err != nil {
			log.Fatal(err)
		}
	}
}

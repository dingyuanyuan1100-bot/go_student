package goGoncurrency

import (
	"testing"
	"time"
)

func TestGoroutineGo(t *testing.T) {
	GoroutineGo()
	time.Sleep(1000 * time.Millisecond)

}
func TestGoroutineGo2(t *testing.T) {
	GoroutineGo2()
}

func TestGoroutineGo3(t *testing.T) {
	Goroutines3()
}

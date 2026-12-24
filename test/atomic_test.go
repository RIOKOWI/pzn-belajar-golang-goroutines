package test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

// TEST ATOMIC
func TestAtomic(t *testing.T){
	var x int64 = 0
	group := sync.WaitGroup{}

	for i := 1; i <= 1000; i++ { // membuat 1000
		go func(){ // go routine
			group.Add(1) // pekerjaan di mulai +1
			for j := 1; j <= 100; j++ { // yang menambahkan value x 100
				atomic.AddInt64(&x, 1) // untuk kelola data primitif
			}
			group.Done() // pekerjaan selesai -1
		}()
	}

	group.Wait() // nunggu sampai selesai
	fmt.Println("counter : ", x)

}
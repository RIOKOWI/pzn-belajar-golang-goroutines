package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMutex(t *testing.T) {
	x := 0
	var mutex sync.Mutex

	for i := 1; i <= 1000; i++ { // membuat 1000
		go func() { // go routine
			for j := 1; j <= 100; j++ { // yang menambahkan value x 100
				mutex.Lock() // 1 go routine akan melakukan lock
				x = x + 1 // lalu increment value variabel
				mutex.Unlock() // lalu lepas lock dan ulangi sampai batas perulangan
			}
			// untuk menghindari race condition
		}()
	}

	time.Sleep(5 * time.Second)
	fmt.Println("counter : ", x)
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestMutex$ pzn-belajar-golang-goroutines/test

// === RUN   TestMutex
// counter :  100000
// --- PASS: TestMutex (5.01s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      5.881s
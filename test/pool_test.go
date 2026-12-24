package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)


func TestPool(t *testing.T){
	var pool sync.Pool
	
	pool.Put("Rio") // masukin data ke pool
	pool.Put("Achyar") // masukin data ke pool
	pool.Put("Resbob") // masukin data ke pool

	for i := 0; i < 10; i++ { // perulangan 10x
		go func() {
			data := pool.Get() // ambil data dari pool dan data nya hilang dari pool
			fmt.Println(data) // tampilin
			pool.Put(data) // balikin data ke pool
		} ()
		
	}

	time.Sleep(3 * time.Second)

}

// Rio
// Rio
// Rio
// Rio
// Rio
// --- PASS: TestPool (3.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      4.101s
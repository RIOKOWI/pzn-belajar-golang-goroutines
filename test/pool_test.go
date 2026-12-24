package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)


func TestPool(t *testing.T){
	pool := sync.Pool{
		New: func() interface {} {
			return "Habis" // default value kalo data nya gak ada
		},
	}
	
	pool.Put("Rio") // masukin data ke pool
	pool.Put("Achyar") // masukin data ke pool
	pool.Put("Resbob") // masukin data ke pool

	for i := 0; i < 10; i++ { // perulangan 10x
		go func() {
			data := pool.Get() // ambil data dari pool dan data nya hilang dari pool
			fmt.Println(data) // tampilin
			time.Sleep(1 * time.Second)
			pool.Put(data) // balikin data ke pool
		} ()
		
	}

	time.Sleep(3 * time.Second)

}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestPool$ pzn-belajar-golang-goroutines/test

// === RUN   TestPool
// Achyar
// Resbob
// Habis
// Habis
// Rio
// Habis
// Habis
// Habis
// Habis
// Habis
// --- PASS: TestPool (3.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      3.873s
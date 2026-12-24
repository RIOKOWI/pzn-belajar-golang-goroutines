package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

var locker = sync.Mutex{}
var cond = sync.NewCond(&locker)
var group = sync.WaitGroup{}


func WaitCond(value int) {
	defer group.Done()
	group.Add(1)
	cond.L.Lock() // locking
	cond.Wait() // nungu dari signal boleh atau nggak untuk lanjut proses selanjutnya
	fmt.Println("Value ", value) // kalo boleh baru lanjut proses
	cond.L.Unlock() // unlock

}

func TestCond(t *testing.T){
	for i := 0; i < 10; i++ {
		go WaitCond(i) // gak bakal ke eksekusi kalo gak ngirim sinyal
	}

	for i := 0; i < 10; i++ {
		go func () {
			time.Sleep(1 * time.Second)
			cond.Signal() // kirim signal setiap 1 detik sekali untuk lanjut ke proses selanjutnya
		} ()
	}
	
	// go func () {
	// 	time.Sleep(1 * time.Second) // tunggu 1 detik dulu
	// 	cond.Broadcast() // semua otomatis jalan tanpa perulangan
	// } ()

	group.Wait()
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestCond$ pzn-belajar-golang-goroutines/test

// === RUN   TestCond
// Value  0
// Value  1
// Value  2
// Value  6
// Value  3
// Value  4
// Value  5
// Value  8
// Value  7
// Value  9
// --- PASS: TestCond (1.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      1.862s
package test

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestGomaxprocs(t *testing.T){
	group := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		group.Add(1)
		go func () { // buat cek berapa go routine yang jalan
			time.Sleep(2 * time.Second)
			group.Done()
		} ()
	}

	fmt.Println("CPU : ", runtime.NumCPU()) // cek berapa cpu di device yang sedang di pakai

	fmt.Println("THREADS", runtime.GOMAXPROCS(-1)) // lihat jumlah threads, kalo di atas 0 mengubah jumlah thread kalo dibawah 0 tidak mengubah apa apa

	fmt.Println("GOROUTINES : ", runtime.NumGoroutine()) // cek berapa go routine yang nyala


	runtime.GOMAXPROCS(20)
	totalThread := runtime.GOMAXPROCS(-1)
	fmt.Println("UBAH THREADS : ", totalThread)


	group.Wait()
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestGomaxprocs$ pzn-belajar-golang-goroutines/test

// === RUN   TestGomaxprocs
// CPU :  4
// THREADS 4
// GOROUTINES :  102
// UBAH THREADS :  20
// --- PASS: TestGomaxprocs (2.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      5.421s

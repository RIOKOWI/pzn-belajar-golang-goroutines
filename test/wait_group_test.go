package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func RunAsync(group *sync.WaitGroup) {
	defer group.Done() // mengurangi counter -1

	group.Add(1) // nambah counter jadi +1

	fmt.Println("Lagi Jalan") // untuk looping
	time.Sleep(1 * time.Second) // letency 1 second
}

func TestWaitGroup(t *testing.T){
	group := &sync.WaitGroup{} // akses dengan pointer

	for i := 0; i < 100; i++ {
		go RunAsync(group) // looping function waitgroup
	}

	group.Wait() // nunggu counter sampai 0
	fmt.Println("Selesai Semua"); // setelah 0 kasih info
}

// Lagi Jalan
// Lagi Jalan
// Lagi Jalan
// Selesai Semua
// --- PASS: TestWaitGroup (1.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      1.853s

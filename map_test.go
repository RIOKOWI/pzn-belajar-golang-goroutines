package test

import (
	"fmt"
	"sync"
	"testing"
)

func AddToMap(data *sync.Map, value int, group *sync.WaitGroup) { // membuat func untuk nambahin data dengan param(key, value, dan waitgroup untuk parameter go routne selesai)
	defer group.Done() // kurangi counter -1 

	group.Add(1) // tambah counter +1

	data.Store(value, value)
}

func TestMap(t *testing.T) {
	data := &sync.Map{}
	group := &sync.WaitGroup{}


	for i := 0; i < 100; i++ {
		go AddToMap(data, i, group) // jalankan go routine untuk nambahin data
	}

	group.Wait() // tungguin sampai counter nya habis

	data.Range(func(key, value interface{}) bool { // iterasi data yang ada di map, interface {} semua data yang di tampung di dalam value any
		fmt.Println(key, ":", value) // tampilkan semua data yang ada di map
		return true
	})
}

// 64 : 64
// 76 : 76
// 57 : 57
// 77 : 77
// 80 : 80
// 12 : 12
// --- PASS: TestMap (0.00s)
// PASS
// ok      pzn-belajar-golang-goroutines   1.404s

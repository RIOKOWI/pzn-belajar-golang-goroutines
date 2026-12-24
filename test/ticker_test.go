package test

import (
	"fmt"
	"testing"
	"time"
)

func TestTicker(t *testing.T) {
	ticker := time.NewTicker(1 * time.Second) // kirim data nya setiap 1 detik sekali

	go func(){
		time.Sleep(5 * time.Second)
		ticker.Stop() // buat berhentiin ticker
	}()
	for tick := range ticker.C { // ambil terus data dari channel dan masukin ke variabel
		fmt.Println(tick) // tampilin data dari variabel
	}
}


// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestTicker$ pzn-belajar-golang-goroutines/test

// === RUN   TestTicker
// 2026-12-24 13:23:00.90778 +0700 +07 m=+1.002249801
// 2026-12-24 13:23:01.90778 +0700 +07 m=+2.002249801
// 2026-12-24 13:23:02.90778 +0700 +07 m=+3.002249801
// {data nya akan terus terkirim dan di tampilkan karna perulangan tanpa henti}


func TestTick(t *testing.T) {
	channel := time.Tick(1 * time.Second) // kirim data nya setiap 1 detik sekali

	
	for tick := range channel { // ambil terus data dari channel dan masukin ke variabel, tidak usah balikin object .C
		fmt.Println(tick) // tampilin data dari variabel
	}
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestTick$ pzn-belajar-golang-goroutines/test

// === RUN   TestTick
// 2026-12-24 13:29:10.7063656 +0700 +07 m=+1.003853401
// 2026-12-24 13:29:11.7063656 +0700 +07 m=+2.003853401
// 2026-12-24 13:29:12.7063656 +0700 +07 m=+3.003853401
// 2026-12-24 13:29:13.7063656 +0700 +07 m=+4.003853401
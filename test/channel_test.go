package test

import (
	"fmt"
	"testing"
	"time"
)

func TestCreateChannel(t *testing.T) {
	channel := make(chan string) // membuat channel dengan tipe data string
	defer close(channel) // setiap setelah buat channel lebih baik di close dulu agar tidak memory leak

	// channel <- "data" // cara mengirim data ke channel


	// get := <- channel // ambil data dari channel dan simpan ke variabel

	// fmt.Println(<- channel) // jika tidak ingin di simpan ke variabel, hanya di parameter

	go func() {
		time.Sleep(2 * time.Second)
		channel <- "Rio Achyar"
		fmt.Println("Done send data to channel")
	}()
	
	get := <- channel
	fmt.Println(get)
	time.Sleep(5 * time.Second)
		
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestCreateChannel$ pzn-belajar-golang-goroutines/test

// === RUN   TestCreateChannel
// Done send data to channel {goroutine yang sudah selesai mengirim data ke channel}
// Rio Achyar {data yang di ambil di dalam channel}
// --- PASS: TestCreateChannel (7.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      7.903s
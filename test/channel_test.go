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


func GiveResp(channel chan string) { // membuat func channel as a parameter, menerima data channel string
	time.Sleep(2 * time.Second) // tunggu beberapa detik sampai data terkirim ke channel
	channel <- "Rio Achyar" // kirim data ke channel
}

func TestChannelParam(t *testing.T){
	channel := make(chan string) // membuat channel

	go GiveResp(channel) // jalankan goroutine

	// nunggu data dikirim dari func GiverResp()

	data := <- channel // ambil data dari channel dan masukan ke variabel
	fmt.Println(data) // tampilkan data yang sudah di ambil oleh variabel
	close(channel) // tutup channel agar tidak memory leak
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestChannelParam$ pzn-belajar-golang-goroutines/test

// === RUN   TestChannelParam
// Rio Achyar
// --- PASS: TestChannelParam (2.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      2.807s



func ChanIn(channel chan<- string){ // chan<- = func parameter untuk memasukkan data ke channel
	time.Sleep(2 * time.Second)
	channel <- "Rio Achyar"
}

func ChanOut(channel <-chan string){ // <-chan = func parameter untuk ambil/nerima data dari channel
	data := <- channel
	fmt.Println(data)
}

func TestInOut(t *testing.T) {
	channel := make(chan string)

	go ChanIn(channel) // jalankan as a goroutines
	go ChanOut(channel) // jalankan as a goroutines

	time.Sleep(5 * time.Second)
	close(channel) // tutup agar tidak memory leak
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestInOut$ pzn-belajar-golang-goroutines/test

// === RUN   TestInOut
// Rio Achyar
// --- PASS: TestInOut (5.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      5.958s



func TestBufferedChannel(t *testing.T){
	channel := make(chan string, 3) // isi 3 slot di dalam channel
	defer close(channel)

	channel <- "Rio"
	channel <- "Tio"
	channel <- "Aio"
	// channel <- "Bio" // deadlock karna slot buffer nya cuma 3 dan 3 data nya belum di ambil

	fmt.Println(cap(channel)) // jumlah slot buffer di channel
	fmt.Println(len(channel)) // jumlah data yang ada di dalam channel
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestBufferedChannel$ pzn-belajar-golang-goroutines/test

// === RUN   TestBufferedChannel
// 3
// 3
// --- PASS: TestBufferedChannel (0.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      0.927s
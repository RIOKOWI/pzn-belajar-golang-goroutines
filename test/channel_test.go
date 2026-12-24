package test

import (
	"fmt"
	"strconv"
	"testing"
	"time"
)


// MEMBUAT CHANNEL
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



// CHANNEL AS A PARAMETER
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



// IN & OUT CHANNEL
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


// BUFFERED CHANNEL
func TestBufferedChannel(t *testing.T){
	channel := make(chan string, 3) // isi 3 slot di dalam channel
	defer close(channel)

	go func() {
		channel <- "Rio"
		channel <- "Tio"
		channel <- "Aio"
		// channel <- "Bio" // deadlock karna slot buffer nya cuma 3 dan 3 data nya belum di ambil
	} ()

	go func() {
		fmt.Println(<- channel)
		fmt.Println(<- channel)
		fmt.Println(<- channel)
		// fmt.Println(<- channel) // deadlock kalau data di buffer tidak ada
	}()

	time.Sleep(2 * time.Second)
	fmt.Println(cap(channel)) // jumlah slot buffer di channel
	fmt.Println(len(channel)) // jumlah data yang ada di dalam channel
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestBufferedChannel$ pzn-belajar-golang-goroutines/test

// === RUN   TestBufferedChannel
// Rio
// Tio
// Aio
// 3
// 0 {data nya udah di ambil}
// --- PASS: TestBufferedChannel (2.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      2.894s



// RANGE CHANNEL
func TestRangeChannel(t *testing.T) {
	channel := make(chan string) // buat unbuffered channel

	go func(){ // masukin 1 data ke channel
		for i := 0; i < 10; i++ { // sampai 10x
			channel <- "Data Ke " + strconv.Itoa(i) // masukin "Data Ke " + integer yang sudah di jadiin string ke channel
		}
		close(channel) // tutup channel nya untuk informasi ke penerima sudah tidak ada data baru lagi
	}()

	// dari kedua itu ulangi terus sampai 10x

	for data := range channel { // ambil 1 data dari channel dan masukin ke variabel sampai channel di tutup
		fmt.Println(data); // tampilin data nya
	}

	fmt.Println("SELESAI");

	
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestRangeChannel$ pzn-belajar-golang-goroutines/test

// === RUN   TestRangeChannel
// Data Ke 0
// Data Ke 1
// Data Ke 2
// Data Ke 3
// Data Ke 4
// Data Ke 5
// Data Ke 6
// Data Ke 7
// Data Ke 8
// Data Ke 9
// SELESAI
// --- PASS: TestRangeChannel (0.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      0.840s


// SELECT CHANNEL
func TestSelectChannel(t *testing.T){
	channel1 := make(chan string)
	channel2 := make(chan string)
	defer close(channel1)
	defer close(channel2)

	go GiveResp(channel1)// jalankan goroutines as param untuk masukin data ke channel
	go GiveResp(channel2)// jalankan goroutines as param untuk masukin data ke channel

	counter := 0
	for {
		select {
		case data := <- channel1: // ambil dan masukin data ke variabel
			fmt.Println("Data dari Channel 1 ", data) // tampilin data yang sudah di ambil
			counter++ // naikin value counter
		case data := <- channel2: // ambil dan masukin data ke variabel
			fmt.Println("Data dari Channel 2 ", data) // tampilin data yang sudah di ambil
			counter++ // naikin value counter
		}
		if counter == 2 { // kalo value counter nya 2
			break // berhentiin perulangan
		}
	}
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestSelectChannel$ pzn-belajar-golang-goroutines/test

// === RUN   TestSelectChannel
// Data dari Channel 1
// Data dari Channel 2
// --- PASS: TestSelectChannel (0.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      0.975s


// DEFAULT SELECT
func TestDefaultSelect(t *testing.T){
	channel1 := make(chan string)
	channel2 := make(chan string)
	defer close(channel1)
	defer close(channel2)

	go GiveResp(channel1)// jalankan goroutines as param untuk masukin data ke channel
	go GiveResp(channel2)// jalankan goroutines as param untuk masukin data ke channel

	counter := 0
	for {
		select {
		case data := <- channel1: // ambil dan masukin data ke variabel
			fmt.Println("Data dari Channel 1 ", data) // tampilin data yang sudah di ambil
			counter++ // naikin value counter
		case data := <- channel2: // ambil dan masukin data ke variabel
			fmt.Println("Data dari Channel 2 ", data) // tampilin data yang sudah di ambil
			counter++ // naikin value counter
		default:
			fmt.Println("Lagi nungguin data nih") // eksekusi ini kalo belum ada data yang masuk
		}
		if counter == 2 { // kalo value counter nya 2
			break // berhentiin perulangan
		}
	}
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestDefaultSelect$ pzn-belajar-golang-goroutines/test

// === RUN   TestDefaultSelect
// Lagi nungguin data nih
// Lagi nungguin data nih
// Lagi nungguin data nih
// Lagi nungguin data nih
// Data dari Channel 1  Rio Achyar
// Data dari Channel 2  Rio Achyar
// --- PASS: TestDefaultSelect (2.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      2.991s


// RACE CONDITION
func TestRaceCondition(t *testing.T) {
	x := 0

	for i := 1; i <= 1000; i++ { // membuat 1000
		go func(){ // go routine
			for j := 1; j <= 100; j++ { // yang menambahkan value x 100
				x = x + 1
			}
		}()
	}

	time.Sleep(5 * time.Second)
	fmt.Println("counter : ", x)
	
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestRaceCondition$ pzn-belajar-golang-goroutines/test

// === RUN   TestRaceCondition
// x :  91928
// --- PASS: TestRaceCondition (10.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      10.994s

// selalu berubah ubah value nya/race condition

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestRaceCondition$ pzn-belajar-golang-goroutines/test

// === RUN   TestRaceCondition
// x :  93962
// --- PASS: TestRaceCondition (5.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      5.829s

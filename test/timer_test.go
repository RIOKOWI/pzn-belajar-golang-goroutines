package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestTimer(t *testing.T) {
	timer := time.NewTimer(5 * time.Second) // buat channel timer nungguin selama 5 detik
	fmt.Println(time.Now()); // tampilkan waktu saat ini buat di compare sama timer channel

	data := <- timer.C // masukin data timer channel ke variabel
	fmt.Println(data) // tampilin data nya 
}


// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestTimer$ pzn-belajar-golang-goroutines/test

// === RUN   TestTimer
// 2026-12-24 13:08:57.4812427 +0700 +07 m=+0.002770901
// 2026-12-24 13:09:02.4812427 +0700 +07 m=+5.002770901 {variabel timer muncul setelah 5 detik}
// --- PASS: TestTimer (5.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      6.642s


func TestTimeAfter(t *testing.T){
	channel := time.After(2 * time.Second)
	data := <-channel // tidak usah sebutin object, langsung aja masukin data dari channel ke variabel
	fmt.Println(data)
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestTimeAfter$ pzn-belajar-golang-goroutines/test

// === RUN   TestTimeAfter
// 2026-12-24 13:12:02.0717582 +0700 +07 m=+2.002249801
// --- PASS: TestTimeAfter (2.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      2.874s


func TestAfterFunc(t *testing.T){
	group := sync.WaitGroup{}
	group.Add(1)

	time.AfterFunc(2 * time.Second, func ()  {
		fmt.Println("di execute setelah 2 detik") // dieksekusi setelah waktu yng di tentukan
		group.Done()
	})

	group.Wait()
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestAfterFunc$ pzn-belajar-golang-goroutines/test

// === RUN   TestAfterFunc
// di execute setelah 2 detik
// --- PASS: TestAfterFunc (2.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      3.199s
package test

import (
	"fmt"
	"time"
	"testing"
)


// MEMBUAT GO ROUTINE
func HelloWorld() {
	fmt.Println("Hello Bob")
}

func TestGoRoutine(t *testing.T) {
	go HelloWorld() // baru ini, karna run secara async
	fmt.Println("Test") // ini dulu

	time.Sleep(1 * time.Second) // warming up selama 1 second
}

// PS C:\Users\owi\pzn-belajar-golang-goroutines\test> go test -v -run=TestGoRoutine
// === RUN   TestGoRoutine
// Test
// Hello Bob
// --- PASS: TestGoRoutine (1.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test    1.798s
// PS C:\Users\owi\pzn-belajar-golang-goroutines\test> 



// TEST GOROTINE SANGAT RINGAN
func DisplayNumber(numb int) {
	fmt.Println("Display ", numb)
}

func TestMuchGoroutine(t *testing.T){ // test go routine sangat ringan
	for i := 0; i < 50000; i++ {
		go DisplayNumber(i)
	}

	time.Sleep(15 * time.Second) // nunggu 15 detik sampai goroutines selesai prosesnya
}

// Display  49989
// Display  49992
// Display  49991
// Display  49993
// Display  49994
// Display  49995
// Display  49996
// Display  49997
// Display  49999
// Display  49998
// --- PASS: TestMuchGoroutine (15.96s)
// PASS
// ok      pzn-belajar-golang-goroutines/test    16.904s
// PS C:\Users\owi\pzn-belajar-golang-goroutines\test> 
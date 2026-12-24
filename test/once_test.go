package test
import (
	"fmt"
	"sync"
	"testing"
)

var counter = 0

func OnlyOnce(){
	counter++
}

func TestOnce(t *testing.T){
	once := sync.Once{}
	group := sync.WaitGroup{}

	for i := 0; i < 100; i++ {
		go func () {
			group.Add(1)
			once.Do(OnlyOnce) // di pake 1 goroutine aja dari banyaknya goroutine
			group.Done()
		} ()
	}

	group.Wait()
	fmt.Println("Counter : ", counter)
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestOnce$ pzn-belajar-golang-goroutines/test

// === RUN   TestOnce
// Counter :  1 {dari 100 go routin cuma 1 aja yang akses Once}
// --- PASS: TestOnce (0.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      0.824s
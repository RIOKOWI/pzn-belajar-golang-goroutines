package test

import (
	"fmt"
	"sync"
	"testing"
	"time"
)


// MUTEX
func TestMutex(t *testing.T) {
	x := 0
	var mutex sync.Mutex

	for i := 1; i <= 1000; i++ { // membuat 1000
		go func() { // go routine
			for j := 1; j <= 100; j++ { // yang menambahkan value x 100
				mutex.Lock() // 1 go routine akan melakukan lock
				x = x + 1 // lalu increment value variabel
				mutex.Unlock() // lalu lepas lock dan ulangi sampai batas perulangan
			}
			// untuk menghindari race condition
		}()
	}

	time.Sleep(5 * time.Second)
	fmt.Println("counter : ", x)
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestMutex$ pzn-belajar-golang-goroutines/test

// === RUN   TestMutex
// counter :  100000
// --- PASS: TestMutex (5.01s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      5.881s


// READ WRITE MUTEX
type BankAccount struct { // membuat struct bank
	RWMutex sync.RWMutex // dengan struct readwrite mutex
	Balance int
}


func (account *BankAccount) AddBalance(amount int) { // func dengan receiver bankaccount untuk add balance
	account.RWMutex.Lock() // 1 go routine akan lakuin lock
	account.Balance = account.Balance + amount // ubah value saat ini + value yang akan di tambah
	account.RWMutex.Unlock() // setelah 1 go routin selsai akan lepas lock
}

func (account *BankAccount) GetBalance() int { // func dengan receiver bankaccount untuk get balance
	account.RWMutex.RLock() // 1 go routin akan membaca dan lock
	balance := account.Balance // ambil value balance terbaru
	account.RWMutex.RUnlock() // setelah data sudah di get akan di unlock
	return balance; // kembalikan value yang sudah di get
}



func TestReadWritexMutex(t *testing.T){
	account := BankAccount{}

	for i := 0; i < 100; i++ {
		go func()  {
			for j := 0; j < 100; j++ {
				account.AddBalance(1) // naikin balance 1 sampai perulangan habis
				fmt.Println(account.GetBalance()) // baru lihat value setelah di ubah
			}
		} ()
	}

	time.Sleep(5 * time.Second);
	fmt.Println("Total Saldo : ", account.GetBalance())
}


// 9994
// 9995
// 9996
// 9997
// 9998
// 9999
// 10000
// Total Saldo :  10000
// --- PASS: TestReadWritexMutex (5.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      5.828s



// DEADLOCK SIMULATION
type UserBalance struct {
	sync.Mutex
	Name string
	Balance int

}



func (user *UserBalance) Lock() {
	user.Mutex.Lock()
}

func (user *UserBalance) Unlock() {
	user.Mutex.Unlock()
}

func (user *UserBalance) Change(amount int) {
	user.Balance = user.Balance + amount
}

func Transfer(user1 *UserBalance, user2 *UserBalance, amount int) {
	user1.Lock()
	fmt.Println("Lock User 1 : ", user1.Name)
	user1.Change(-amount)

	time.Sleep(2 * time.Second) // latency
	
	user2.Lock()
	fmt.Println("Lock User 2 : ", user2.Name)
	user2.Change(amount)

	time.Sleep(2 * time.Second) // latency

	user1.Unlock()
	user2.Unlock()
}


func TestDeadLock(t *testing.T) {
	user1 := UserBalance{
		Name: "Rio",
		Balance: 100000,
	}
	user2 := UserBalance{
		Name: "Achyar",
		Balance: 100000,
	}

	// jalanin goroutines dengan simulasi deadlock(menjalankan 2 func yang saling lock secara bersamaan)
	go Transfer(&user1, &user2, 10000) // kirim dari pointer value user1 , user 2 dan jumlah transfer nya berapa
	go Transfer(&user2, &user1, 10000) // kirim dari pointer value user1 , user 2 dan jumlah transfer nya berapa

	time.Sleep(7 * time.Second)

	fmt.Println("User 1 : ", user1.Name, "| Saldo : ", user1.Balance)
	fmt.Println("User 2 : ", user2.Name, "| Saldo : ", user2.Balance)

}

// === RUN   TestDeadLock
// Lock User 1 :  Achyar {deadlock di user 1 tidak pernah ke user 2}
// Lock User 1 :  Rio {2 go routine saling menunggu}
// User 1 :  Rio | Saldo :  90000
// User 2 :  Achyar | Saldo :  90000
// --- PASS: TestDeadLock (7.00s)
// PASS
// ok      pzn-belajar-golang-goroutines/test      (cached)
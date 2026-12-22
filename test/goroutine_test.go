package test

import (
	"fmt"
	"time"
	"testing"
)

func HelloWorld() {
	fmt.Println("Hello Bob")
}

func TestGoRoutine(t *testing.T) {
	go HelloWorld() // baru ini, karna run secara async
	fmt.Println("Test") // ini dulu

	time.Sleep(1 * time.Second) // warming up selama 1 second
}
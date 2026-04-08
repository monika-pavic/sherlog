package main

import (
	"fmt"
	"os"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	data := make(chan []byte)

	go func() {
		defer wg.Done()
		path := "/dev/input/event1"

		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error opening file:", err)
			os.Exit(2)
		}
		defer f.Close()

		b1 := make([]byte, 64)
		for true {
			n1, err := f.Read(b1)
			if err != nil {
				fmt.Println("error!help!")
				return
			}
			data <- b1[:n1]
		}
	}()

	go func() {
		defer wg.Done()
		for true {
			keylog := <-data
			fmt.Println(keylog)
		}
	}()

	wg.Wait()
}

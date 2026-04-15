package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"sync"
)

type inputEvent struct {
	inputType  int
	inputCode  int
	inputValue int
}

func newInputEvent() *inputEvent {
	ie := inputEvent{}
	return &ie
}

func main() {
	codes := mapCodes("/usr/include/linux/input-event-codes.h")

	var wg sync.WaitGroup
	wg.Add(2)

	data := make(chan inputEvent)

	go func() {
		defer wg.Done()
		path := "/dev/input/event4"

		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error opening file:", err)
			os.Exit(2)
		}
		defer f.Close()

		b1 := make([]byte, 24)
		for true {
			_, err := f.Read(b1)
			if err != nil {
				fmt.Println("error!help!")
				return
			}

			ie := newInputEvent()
			ie.inputType = int(binary.LittleEndian.Uint16(b1[16:18]))
			ie.inputCode = int(binary.LittleEndian.Uint16(b1[18:20]))
			ie.inputValue = int(binary.LittleEndian.Uint32(b1[20:24]))

			if ie.inputType == 1 && ie.inputValue == 1 {
				data <- *ie
			}
		}
	}()

	go func() {
		defer wg.Done()
		for true {
			keylog := <-data
			key := codes[keylog.inputCode]
			if key == "ENTER" {
				fmt.Println()
			} else if key == "SPACE" {
				fmt.Print(" ")
			} else {
				fmt.Print(key)
			}
		}
	}()

	wg.Wait()
}

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"sync"
)

type inputEvent struct {
	inputType  uint16
	inputCode  uint16
	inputValue uint32
}

//import "encoding/binary"

//event := inputEvent{}
//err := binary.Read(f, binary.LittleEndian, &event)

func newInputEvent() *inputEvent {
	ie := inputEvent{}
	return &ie
}

func main() {

	var wg sync.WaitGroup
	wg.Add(2)

	data := make(chan inputEvent)

	go func() {
		defer wg.Done()
		path := "/dev/input/event1"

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
			ie.inputType = binary.LittleEndian.Uint16(b1[16:18])
			ie.inputCode = binary.LittleEndian.Uint16(b1[18:20])
			ie.inputValue = binary.LittleEndian.Uint32(b1[20:24])
			// for i, b := range b1[16:] {
			// 	fmt.Printf("b1[%02d] = 0x%02X = %08b\n", i, b, b)
			// }
			// fmt.Println()
			// fmt.Print(" - >")
			// fmt.Print(b1[16:])
			// fmt.Print(" - >")
			// fmt.Println(ie)
			if ie.inputType == 1 && ie.inputValue == 1 {
				data <- *ie
			}
		}
	}()

	go func() {
		defer wg.Done()
		for true {
			keylog := <-data
			fmt.Println(keylog.inputCode)
		}
	}()

	wg.Wait()
}

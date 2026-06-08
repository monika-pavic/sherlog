package ebpf

import (
	"encoding/binary"
	"log"
	"time"
	"bytes"
	"os/signal"
	"syscall"
	"os"

	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/ringbuf"
	"github.com/cilium/ebpf/rlimit"
)

// Converts a C char array to a Go string, stopping at the first null byte.
func modNameString(raw [64]int8) string {
	bytes := make([]byte, 0, len(raw))
	for _, c := range raw {
		if c == 0 {
			break
		}
		bytes = append(bytes, byte(c))
	}
	return string(bytes)
}

type NotifierResult struct {
	Pid         uint32
	Modulname   string
	Timestamp   uint64
}

// Runs in a separate goroutine and hooks the keyboard notifier registration and unregistration.
// Delivers results via channel when the program is interrupted.
func HookKeyboardNotifier(eventChan chan<- NotifierResult) {


		// Subscribe to signals for terminating the program.
	stopper := make(chan os.Signal, 1)
	signal.Notify(stopper, os.Interrupt, syscall.SIGTERM)

	if err := rlimit.RemoveMemlock(); err != nil {
		log.Fatalf("rlimit: %v", err)
	}

	objs := bpfObjects{}
	if err := loadBpfObjects(&objs, nil); err != nil {
		log.Fatalf("loadBpfObjects: %v", err)
	}
	defer objs.Close()


	RegisterKprobe, err := link.Kprobe(
		"register_keyboard_notifier",
		objs.RegisterKeyboardNotifier,
		nil,
	)
	if err != nil {
		log.Fatalf("kprobe attach register_keyboard_notifier: %v", err)
	}
	defer RegisterKprobe.Close()


	// LinkKprobe, err := link.Kprobe(
	// 	"do_init_module",
	// 	objs.DoInitModule,
	// 	nil,
	// )
	// if err != nil {
	// 	log.Fatalf("kprobe attach do_init_module: %v", err)
	// }
	// defer LinkKprobe.Close()

	// Open a ringbuf reader from userspace RINGBUF map described in the
	// eBPF C program.
	rd, err := ringbuf.NewReader(objs.Notifiers)
	if err != nil {
		log.Fatalf("opening ringbuf reader: %s", err)
	}
	defer rd.Close()

	tick := time.NewTicker(time.Second)
	defer tick.Stop()

		// Close the reader when the process receives a signal, which will exit
	// the read loop.
	go func() {
		<-stopper

		if err := rd.Close(); err != nil {
			log.Fatalf("closing ringbuf reader: %s", err)
		}
	}()
	
	for {
		record, err := rd.Read()
		if err != nil {
			if err == ringbuf.ErrClosed {
				return
			}
			log.Printf("reading from ringbuf: %s", err)
			continue
		}

		var event NotifierResult
		if err := binary.Read(bytes.NewBuffer(record.RawSample), binary.LittleEndian, &event); err != nil {
			log.Printf("parsing ringbuf record: %s", err)
			continue
		}
		eventChan <- event
	}

}

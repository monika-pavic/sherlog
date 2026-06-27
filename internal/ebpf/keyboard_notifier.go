package ebpf

import (
	"bytes"
	"encoding/binary"
	"log"

	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/ringbuf"
	"github.com/cilium/ebpf/rlimit"
)

type rawNotifierEvent struct {
	Timestamp uint64
	Pid       uint32
	Module    [64]byte
}

type NotifierResult struct {
	Timestamp uint64
	Pid       uint32
	Module    string
}

func moduleName(raw [64]byte) string {
	if idx := bytes.IndexByte(raw[:], 0); idx >= 0 {
		return string(raw[:idx])
	}
	return string(raw[:])
}

func HookKeyboardNotifier() (NotifierResult, error) {
	//stopper := make(chan os.Signal, 1)
	//signal.Notify(stopper, os.Interrupt, syscall.SIGTERM)

	if err := rlimit.RemoveMemlock(); err != nil {
		log.Fatalf("rlimit: %v", err)
	}

	objs := bpfObjects{}
	if err := loadBpfObjects(&objs, nil); err != nil {
		log.Fatalf("loadBpfObjects: %v", err)
	}
	defer objs.Close()

	registerKprobe, err := link.Kprobe("register_keyboard_notifier", objs.RegisterKeyboardNotifier, nil)
	if err != nil {
		log.Fatalf("kprobe attach register_keyboard_notifier: %v", err)
	}
	defer registerKprobe.Close()

	doInitModuleKprobe, err := link.Kprobe("do_init_module", objs.DoInitModule, nil)
	if err != nil {
		log.Fatalf("kprobe attach do_init_module: %v", err)
	}
	defer doInitModuleKprobe.Close()

	rd, err := ringbuf.NewReader(objs.Notifiers)
	if err != nil {
		log.Fatalf("opening ringbuf reader: %s", err)
	}
	defer rd.Close()

	for {
		record, err := rd.Read()
		if err != nil {
			return NotifierResult{}, err
		}

		var raw rawNotifierEvent
		if err := binary.Read(bytes.NewBuffer(record.RawSample), binary.LittleEndian, &raw); err != nil {
			continue
		}

		return NotifierResult{
			Timestamp: raw.Timestamp,
			Pid:       raw.Pid,
			Module:    moduleName(raw.Module),
		}, nil
	}
}

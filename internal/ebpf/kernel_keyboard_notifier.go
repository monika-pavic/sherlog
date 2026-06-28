package ebpf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"

	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/ringbuf"
	"github.com/cilium/ebpf/rlimit"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/helpers"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/logger"
)

type KeyboardNotifierEvent struct {
	PID        uint32
	Timestamp  uint64
	Comm       string
	ModuleName string
}

type RawKeyboardNotifierEvent struct {
	Timestamp    uint64
	PID          uint32
	_            uint32 // Alignment
	CallbackAddr uint64
	Comm         [16]byte
}

type KeyboardNotifierListener struct {
	objects *kernel_keyboard_notifierObjects
	kprobe  link.Link
	reader  *ringbuf.Reader

	// Channel consumed by Scan()
	Events chan KeyboardNotifierEvent

	mu        sync.RWMutex
	closeOnce sync.Once
}

func NewKeyBoardNotifierListener() (*KeyboardNotifierListener, error) {

	if err := rlimit.RemoveMemlock(); err != nil {
		return nil, fmt.Errorf("remove memlock: %w", err)
	}
	logger.AppLogger.Info("[SCAN] KeyboardNotifierListener: Initializing...")

	objs := kernel_keyboard_notifierObjects{}
	if err := loadKernel_keyboard_notifierObjects(&objs, nil); err != nil {
		logger.AppLogger.Info("[SCAN] KeyboardNotifierListener: Failed to load BPF objects...")
		return nil, fmt.Errorf("load BPF objects: %w", err)
	}

	kprobe, err := link.Kprobe(
		"register_keyboard_notifier",
		objs.RegisterKeyboardNotifier,
		nil,
	)
	if err != nil {
		objs.Close()
		logger.AppLogger.Error("[SCAN] KeyboardNotifierListener: Failed to attach kprobe", err)
		return nil, fmt.Errorf("attach kprobe: %w", err)
	}

	logger.AppLogger.Info("[SCAN] KeyboardNotifierListener: Kprobe attached successfully")
	reader, err := ringbuf.NewReader(
		objs.KeyboardNotifiers,
	)
	if err != nil {
		kprobe.Close()
		objs.Close()
		return nil, fmt.Errorf("open ringbuffer: %w", err)
	}

	logger.AppLogger.Info("[SCAN] KeyboardNotifierListener: Initialized successfully")

	return &KeyboardNotifierListener{
		objects: &objs,
		kprobe:  kprobe,
		reader:  reader,
		Events:  make(chan KeyboardNotifierEvent, 1024),
	}, nil
}

func (h *KeyboardNotifierListener) Close() error {

	var closeErr error

	h.closeOnce.Do(func() {

		h.mu.Lock()
		defer h.mu.Unlock()

		if h.reader != nil {
			closeErr = h.reader.Close()
			h.reader = nil
		}

		if h.kprobe != nil {
			_ = h.kprobe.Close()
			h.kprobe = nil
		}

		if h.objects != nil {
			_ = h.objects.Close()
			h.objects = nil
		}
	})

	return closeErr
}

func (h *KeyboardNotifierListener) ReadRingBufferItems() {

	defer close(h.Events)

	for {

		record, err := h.reader.Read()
		if err != nil {
			// Reader wurde geschlossen
			return
		}

		var raw RawKeyboardNotifierEvent

		if err := binary.Read(
			bytes.NewReader(record.RawSample),
			binary.LittleEndian,
			&raw,
		); err != nil {
			continue
		}

		symbols, err := helpers.LoadKernelSymbols()
		if err != nil {
			panic(err)
		}
		moduleName := symbols.ResolveKernelModule(raw.CallbackAddr)

		h.Events <- KeyboardNotifierEvent{
			PID:        raw.PID,
			Timestamp:  raw.Timestamp,
			Comm:       helpers.BytesToString(raw.Comm[:]),
			ModuleName: moduleName,
		}
	}
}

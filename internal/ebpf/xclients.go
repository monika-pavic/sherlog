package ebpf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/ringbuf"
	"github.com/cilium/ebpf/rlimit"
)

type X11Client struct {
	PID    uint32
	Socket string
}

type rawX11ClientEvent struct {
	PID    uint32
	Socket [108]byte
}

type X11SocketListener struct {
	objects    *xclientsObjects
	tracepoint link.Link
	reader     *ringbuf.Reader
	mu         sync.RWMutex
	closeOnce  sync.Once
}

func HookX11SocketListener() (listener *X11SocketListener, err error) {

	if err = rlimit.RemoveMemlock(); err != nil {
		err = fmt.Errorf("remove memlock: %w", err)
		return
	}

	objs := xclientsObjects{}
	if err = loadXclientsObjects(&objs, nil); err != nil {
		err = fmt.Errorf("load x11 BPF objects: %w", err)
		return
	}

	var tracepoint link.Link
	cleanupOnError := func() {
		if err != nil {
			if tracepoint != nil {
				_ = tracepoint.Close()
			}
			_ = objs.Close()
		}
	}
	defer cleanupOnError()

	tracepoint, err = link.Tracepoint("syscalls", "sys_enter_connect", objs.X11SocketListener, nil)
	if err != nil {
		err = fmt.Errorf("attach x11 tracepoint: %w", err)
		return
	}

	var reader *ringbuf.Reader
	reader, err = ringbuf.NewReader(objs.X11Notifiers)
	if err != nil {
		err = fmt.Errorf("open x11 ringbuf: %w", err)
		return
	}

	listener = &X11SocketListener{
		objects:    &objs,
		tracepoint: tracepoint,
		reader:     reader,
	}
	return
}

func (h *X11SocketListener) Close() error {

	var closeErr error
	h.closeOnce.Do(func() {
		h.mu.Lock()
		defer h.mu.Unlock()

		if h.reader != nil {
			closeErr = h.reader.Close()
			h.reader = nil
		}
		if h.tracepoint != nil {
			_ = h.tracepoint.Close()
			h.tracepoint = nil
		}
		if h.objects != nil {
			_ = h.objects.Close()
			h.objects = nil
		}
	})

	return closeErr
}

func (h *X11SocketListener) ReadAvailable(timeout time.Duration) ([]X11Client, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	reader := h.reader

	if reader == nil {
		return nil, fmt.Errorf("X11 ringbuf reader is closed")
	}


	// Set a deadline for reading from the ring buffer if a timeout is specified
	if timeout > 0 {
		reader.SetDeadline(time.Now().Add(timeout))
		defer func() {
			reader.SetDeadline(time.Time{})
		}()
	}

	clients := make([]X11Client, 0, 32)
	eventCount := 0

	for {
		record, err := reader.Read()
		if err != nil {
			if timeout > 0 {
				break
			}
			return clients, err
		}

		// Decode the raw event data into a structured format
		// Total: 112 Byte
		//			0       4 Byte        pid
		//			4       108 Byte      socket

		var raw rawX11ClientEvent
		if len(record.RawSample) != 112 {
			continue
		}

		// Read first 4 bytes as PID and the next 108 bytes as socket path
		// Use binary.LittleEndian as Linux X86_64 uses little-endian byte order
		raw.PID = binary.LittleEndian.Uint32(record.RawSample[:4])
		copy(raw.Socket[:], record.RawSample[4:])

		client := X11Client{
			PID:    raw.PID,
			Socket: bytesToString(raw.Socket),
		}
		clients = append(clients, client)
		eventCount++
	}

	return clients, nil
}

func bytesToString(raw [108]byte) string {
	if idx := bytes.IndexByte(raw[:], 0); idx >= 0 {
		result := string(raw[:idx])
		return result
	}
	result := string(raw[:])
	return result
}


package ebpf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sync"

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
	// Channel to send X11Client events to the Scan() function
	Events chan X11Client

	mu        sync.RWMutex
	closeOnce sync.Once
}

func NewX11SocketListener() (listener *X11SocketListener, err error) {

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
		Events:     make(chan X11Client, 1024),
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

func (h *X11SocketListener) ReadRingBufferItems() {
	defer close(h.Events)

	for {
		record, err := h.reader.Read()
		if err != nil {
			// Exit on reader closed
			return
		}

		if len(record.RawSample) != binary.Size(rawX11ClientEvent{}) {
			continue
		}

		var raw rawX11ClientEvent

		raw.PID = binary.LittleEndian.Uint32(record.RawSample[:4])
		copy(raw.Socket[:], record.RawSample[4:])

		// Send the event to the channel
		h.Events <- X11Client{
			PID:    raw.PID,
			Socket: bytesToString(raw.Socket),
		}
	}
}

func bytesToString(raw [108]byte) string {
	if idx := bytes.IndexByte(raw[:], 0); idx >= 0 {
		result := string(raw[:idx])
		return result
	}
	result := string(raw[:])
	return result
}

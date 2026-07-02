package kernel

import (
	"fmt"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/candidates"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/ebpf"
)

type KernelScanner struct {
	KernelModules           map[string]bool
	KernelListener          *ebpf.KeyboardNotifierListener
}

func NewKernelScanner() *KernelScanner {
	listener, err := ebpf.NewKeyBoardNotifierListener()
	if err != nil {
		return &KernelScanner{KernelModules: make(map[string]bool), KernelListener: nil}
	}
	go listener.ReadRingBufferItems() // Start reading events from the eBPF ring buffer in a separate goroutine
	return &KernelScanner{KernelModules: make(map[string]bool), KernelListener: listener}
}

func (s *KernelScanner) GetType() candidates.CandidateType {
	return candidates.Kernel
}

func (s *KernelScanner) Scan() ([]candidates.ICandidate, error) {
	if s.KernelListener == nil {
		return nil, fmt.Errorf("kernel listener is not initialized")
	}

	fmt.Printf("[SCAN] KernelScanner: Scanning for kernel events...\n")

	var results []candidates.ICandidate

	// Read the eBPF Ringbuffer events from the channel
	for {
		select {
		case client, ok := <-s.KernelListener.Events:
			if !ok {
				return nil, fmt.Errorf("kernel event channel closed")
			}

			newCandidate, err := candidates.CreateCandidate(candidates.Kernel, int(client.PID))
			if err != nil {
				continue
			}
			// Fill KernelCandidate with all other information
			newCandidate.SetKernelInformation(client.ModuleName, client.Timestamp, client.Comm)
			results = append(results, newCandidate)

		default:
			// Print the canditates found so far with all the information collected
			for _, candidate := range results {
				fmt.Printf("[SCAN] KernelCandidate found: %s\n", candidate.ToString())
			}
			return results, nil
		}
	}
}

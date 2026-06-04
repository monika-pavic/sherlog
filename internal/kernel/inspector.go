package kernel

import ( 
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/kernel/ebpf"
	"fmt"
)


// Update Candidate list and add new candidates to it, if they are not already in the list.
// Bigscan gets called once asynchron as a groutine and calls the ebpf hook, which delivers results via channel. 
// The results are then checked for new candidates and added to the candidate list if they are not already in it.
// calls ebpf hook and returns results as candidates
// check if already exists
func BigInspect() {
	eventChannel := make(chan ebpf.NotifierResult, 100)

go ebpf.HookKeyboardNotifier(eventChannel)

	// endless for loop
	// implement ticker for phase2

	for event := range eventChannel {
		fmt.Printf("PID: %d, Module: %s, Timestamp: %d\n", event.Pid, event.Modulname, event.Timestamp)
	}
}
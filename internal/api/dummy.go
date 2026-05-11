package api

func DummyProcesses() []ProcessInfo {
	return []ProcessInfo{
		{
			PID:        1234,
			Name:       "theBash",
			State:      "sleeping",
			Cmdline:    "/usr/bin/bash",
			EventFiles: []string{},
			RiskScore:  5,
		},
		{
			PID:        2345,
			Name:       "foot-key-reader-demo",
			State:      "running",
			Cmdline:    "/tmp/foot-key-reader-demo --watch",
			EventFiles: []string{"/dev/input/event3", "/dev/input/event5"},
			RiskScore:  92,
		},
		{
			PID:        3456,
			Name:       "theEditor",
			State:      "sleeping",
			Cmdline:    "/usr/bin/theEditor notes.txt",
			EventFiles: []string{"/dev/input/event3"},
			RiskScore:  28,
		},
	}
}

package api

func DummyProcesses() []ProcessInfo {
	return []ProcessInfo{
		{
			PID:        1234,
			Name:       "bash",
			State:      "sleeping",
			Cmdline:    "/usr/bin/bash",
			EventFiles: []string{},
			RiskScore:  5,
		},
		{
			PID:        2345,
			Name:       "secret-key-reader-demo",
			State:      "running",
			Cmdline:    "/tmp/secret-key-reader-demo --watch",
			EventFiles: []string{"/dev/input/event3", "/dev/input/event5"},
			RiskScore:  92,
		},
		{
			PID:        3456,
			Name:       "code-editor",
			State:      "sleeping",
			Cmdline:    "/usr/bin/code notes.txt",
			EventFiles: []string{"/dev/input/event3"},
			RiskScore:  28,
		},
		{
			PID:        4567,
			Name:       "browser",
			State:      "running",
			Cmdline:    "/usr/bin/firefox",
			EventFiles: []string{},
			RiskScore:  14,
		},
		{
			PID:        9992,
			Name:       "loggyLogger",
			State:      "running",
			Cmdline:    "/usr/bin/loggyLogger",
			EventFiles: []string{},
			RiskScore:  99,
		},
		{
			PID:        5367,
			Name:       "system-monitor",
			State:      "running",
			Cmdline:    "/usr/bin/system-monitor",
			EventFiles: []string{},
			RiskScore:  19,
		},
		{
			PID:        8833,
			Name:       "test-process",
			State:      "running",
			Cmdline:    "/usr/bin/test-process",
			EventFiles: []string{},
			RiskScore:  34,
		},
	}
}

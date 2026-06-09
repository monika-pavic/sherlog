package api

func DummyProcessesResponse() ProcessesResponse {
	return ProcessesResponse{
		Candidates: []ProcessCandidate{
			{
				Type:  CandidateTypeInput,
				Score: 92,
				Process: GeneralProcessInfo{
					PID:        2345,
					PPID:       1234,
					Name:       "secret-key-reader-demo",
					State:      "running",
					Cmd:        "/tmp/secret-key-reader-demo --watch",
					Cmdline:    "/tmp/secret-key-reader-demo --watch",
					CreateTime: 1715000200,
					BinPath:    "/tmp/secret-key-reader-demo",
					UIDs:       []uint32{1000},
				},
				DevInput: &DevInputEvidence{
					EventFiles: []string{"/dev/input/event3", "/dev/input/event5"},
					NetworkConnections: []NetworkConnection{
						{
							PID:        2345,
							LocalAddr:  "192.168.178.41:53342",
							RemoteAddr: "203.0.113.42:443",
							Protocol:   "tcp",
							State:      "ESTABLISHED",
							Inode:      28346,
						},
					},
					SocketRefs: []SocketRef{
						{PID: 2345, Inode: 28346},
					},
					OpenFiles: []OpenFile{
						{Path: "/tmp/secret-key-reader-demo.log", Inode: 764221, Access: "write"},
						{Path: "/home/ronaldo/.cache/session.keys", Inode: 912304, Access: "write"},
					},
				},
			},
			{
				Type:  CandidateTypeInput,
				Score: 28,
				Process: GeneralProcessInfo{
					PID:        3456,
					PPID:       1200,
					Name:       "code-editor",
					State:      "sleeping",
					Cmd:        "/usr/bin/code notes.txt",
					Cmdline:    "/usr/bin/code notes.txt",
					CreateTime: 1715000300,
					BinPath:    "/usr/bin/code",
					UIDs:       []uint32{1000},
				},
				DevInput: &DevInputEvidence{
					EventFiles: []string{"/dev/input/event3"},
					OpenFiles: []OpenFile{
						{Path: "/home/ronaldo/notes.txt", Inode: 823551, Access: "read"},
					},
				},
			},
			{
				Type:  CandidateTypeInput,
				Score: 99,
				Process: GeneralProcessInfo{
					PID:        9992,
					PPID:       1,
					Name:       "loggyLogger",
					State:      "running",
					Cmd:        "/usr/bin/loggyLogger",
					Cmdline:    "/usr/bin/loggyLogger",
					CreateTime: 1715000500,
					BinPath:    "/usr/bin/loggyLogger",
					UIDs:       []uint32{0},
				},
				DevInput: &DevInputEvidence{
					OpenFiles: []OpenFile{
						{Path: "/var/log/loggyLogger/output.log", Inode: 193801, Access: "write"},
					},
				},
			},
			{
				Type:  CandidateTypeKernel,
				Score: 100,
				Process: GeneralProcessInfo{
					PID:        77,
					PPID:       2,
					Name:       "sherlog-keyboard-hook",
					State:      "loaded",
					Cmd:        "kernel module",
					Cmdline:    "kernel module",
					CreateTime: 1715000800,
					BinPath:    "/lib/modules/sherlog-keyboard-hook.ko",
				},
				Kernel: &KernelEvidence{
					ModuleName:    "sherlog-keyboard-hook",
					State:         "loaded",
					Active:        true,
					RegisterTime:  1715000800,
					Hook:          "keyboard_notifier",
					MemoryAddress: "0xffffffffc0810000",
				},
			},
			{
				Type:  CandidateTypeGraphical,
				Score: 92,
				Process: GeneralProcessInfo{
					PID:        2345,
					PPID:       1234,
					Name:       "secret-key-reader-demo",
					State:      "running",
					Cmd:        "/tmp/secret-key-reader-demo --watch",
					Cmdline:    "/tmp/secret-key-reader-demo --watch",
					CreateTime: 1715000200,
					BinPath:    "/tmp/secret-key-reader-demo",
					UIDs:       []uint32{1000},
				},
				Graphical: &GraphicalEvidence{
					CmdLine:    "/tmp/secret-key-reader-demo --watch",
					HasInputFD: true,
					SuspReason: "opens /dev/input/* directly",
				},
			},
			{
				Type:  CandidateTypeGraphical,
				Score: 14,
				Process: GeneralProcessInfo{
					PID:        4567,
					PPID:       1200,
					Name:       "browser",
					State:      "running",
					Cmd:        "/usr/bin/firefox",
					Cmdline:    "/usr/bin/firefox",
					CreateTime: 1715000400,
					BinPath:    "/usr/bin/firefox",
					UIDs:       []uint32{1000},
				},
				Graphical: &GraphicalEvidence{
					NetworkConnections: []NetworkConnection{
						{
							PID:        4567,
							LocalAddr:  "192.168.178.41:53120",
							RemoteAddr: "93.184.216.34:443",
							Protocol:   "tcp",
							State:      "ESTABLISHED",
							Inode:      27496,
						},
					},
					SocketRefs: []SocketRef{
						{PID: 4567, Inode: 27496},
					},
				},
			},
			{
				Type:  CandidateTypeGraphical,
				Score: 34,
				Process: GeneralProcessInfo{
					PID:        8833,
					PPID:       1200,
					Name:       "test-process",
					State:      "running",
					Cmd:        "/usr/bin/test-process",
					Cmdline:    "/usr/bin/test-process",
					CreateTime: 1715000700,
					BinPath:    "/usr/bin/test-process",
					UIDs:       []uint32{1000},
				},
				Graphical: &GraphicalEvidence{
					CmdLine:    "/usr/bin/test-process",
					HasInputFD: false,
					SuspReason: "not in known graphical process allowlist",
				},
			},
		},
	}
}

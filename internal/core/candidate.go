package core

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/collectors/psinfo"
)

// Why is there no PID ?
type Candidate struct {
	info    psinfo.ProcessInfo
	network []network.NetworkConnection
	files   []files.OpenFile
}

// func newCandidate(info psinfo.ProcessInfo, network []network.NetworkConnection, files []files.OpenFile) Candidate {
// 	return Candidate{
// 		info:    info,
// 		network: network,
// 		files:   files,
// 	}
// }

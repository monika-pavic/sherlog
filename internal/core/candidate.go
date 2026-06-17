package core

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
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

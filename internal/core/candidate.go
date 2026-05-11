package core

import (
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/files"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/network"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/modules/psinfo"
)

type Candidate struct {
	info    psinfo.ProcessInfo
	network network.NetworkConnection
	files   files.ProcessFiles
}

func newCandidate(info psinfo.ProcessInfo, network network.NetworkConnection, files files.ProcessFiles) Candidate {
	return Candidate{
		info:    info,
		network: network,
		files:   files,
	}
}

package psinfo

import (
	"fmt"

	psutil "github.com/shirou/gopsutil/v4/process"
)

type PsInfo interface {
}

type ProcessInfo struct {
	pid      int32
	ppid     int32
	cmd      string
	name     string
	uptime   int64
	uids     []uint32
	children *[]*psutil.Process
	binPath  string
}

func (p *ProcessInfo) String() string {
	if p == nil {
		return "<nil>"
	}
	return fmt.Sprintf("ProcessInfo{pid:%d, ppid:%d, name:%q, cmd:%q, uptime:%d, uids:%v, children:%v, binPath:%q}",
		p.pid, p.ppid, p.name, p.cmd, p.uptime, p.uids, p.children, p.binPath)
}

type RelevantProcesses []ProcessInfo

// func GenerateProcessInfos(psMap map[int][string]) []ProcessInfo {
// 	var result []ProcessInfo
// 	for pid := range psMap {
// 		result = append(result, NewProcessInfo(int32(pid)))
// 	}
// 	return result
// }

func NewProcessInfo(pid int) ProcessInfo {

	ps, _ := psutil.NewProcess(int32(pid))

	psPpid, _ := ps.Ppid()
	psCmd, _ := ps.Cmdline()
	psName, _ := ps.Name()
	psCreateTime, _ := ps.CreateTime()
	//psUptime := psCreateTime - time.Now().Unix()
	psUids, _ := ps.Uids()
	psChildren, _ := ps.Children()
	psBinPath, _ := ps.Exe()

	return ProcessInfo{
		pid:      int32(pid),
		ppid:     int32(psPpid),
		cmd:      psCmd,
		name:     psName,
		uptime:   psCreateTime,
		uids:     psUids,
		children: &psChildren,
		binPath:  psBinPath,
	}
}

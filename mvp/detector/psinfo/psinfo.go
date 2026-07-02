package psinfo

import (
	psutil "github.com/shirou/gopsutil/v4/process"
)

type PsInfo interface {
}

type ProcessInfo struct {
	pid        int32
	ppid       int32
	cmdline    string
	name       string
	uptime     int64
	uids       []uint32
	children   *[]*psutil.Process
	binPath    string
	eventFiles []string
}

type RelevantProcesses []ProcessInfo

func GenerateProcessInfos(psMap map[int][]string) []ProcessInfo {
	var result []ProcessInfo
	for pid, files := range psMap {
		result = append(result, NewProcessInfo(int32(pid), files))
	}
	return result
}

func NewProcessInfo(pid int32, eventFiles []string) ProcessInfo {

	ps, _ := psutil.NewProcess(pid)

	psPpid, _ := ps.Ppid()
	psCmdLine, _ := ps.Cmdline()
	psName, _ := ps.Name()
	psCreateTime, _ := ps.CreateTime()
	//psUptime := psCreateTime - time.Now().Unix()
	psUids, _ := ps.Uids()
	psChildren, _ := ps.Children()
	psBinPath, _ := ps.Exe()

	return ProcessInfo{
		pid:        pid,
		ppid:       psPpid,
		cmdline:    psCmdLine,
		name:       psName,
		uptime:     psCreateTime,
		uids:       psUids,
		children:   &psChildren,
		binPath:    psBinPath,
		eventFiles: eventFiles,
	}

}

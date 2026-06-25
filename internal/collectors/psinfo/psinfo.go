package psinfo

import (
	"fmt"
	"strings"

	psutil "github.com/shirou/gopsutil/v4/process"
)

type ProcessInfo struct {
	Pid      int32
	Ppid     int32
	Cmd      string
	Name     string
	Uptime   int64
	Uids     []uint32
	Children *[]*psutil.Process
	BinPath  string
}

func (p *ProcessInfo) String() string {
	if p == nil {
		return "<nil>"
	}
	return fmt.Sprintf("ProcessInfo{pid:%d, ppid:%d, name:%q, cmd:%q, uptime:%d, uids:%v, children:%v, binPath:%q}",
		p.Pid, p.Ppid, p.Name, p.Cmd, p.Uptime, p.Uids, p.Children, p.BinPath)
}

func (p *ProcessInfo) ToString() string {
	if p == nil {
		return "<nil>"
	}

	var buf strings.Builder

	buf.WriteString("=== Process Information ===\n")

	buf.WriteString(fmt.Sprintf("  PID:      %d\n", p.Pid))
	buf.WriteString(fmt.Sprintf("  PPID:     %d\n", p.Ppid))
	buf.WriteString(fmt.Sprintf("  Name:     %s\n", p.Name))
	buf.WriteString(fmt.Sprintf("  Command:  %s\n", p.Cmd))
	buf.WriteString(fmt.Sprintf("  BinPath:  %s\n", p.BinPath))
	buf.WriteString(fmt.Sprintf("  Uptime:   %d seconds\n", p.Uptime))

	buf.WriteString(fmt.Sprintf("  UIDs:     %v\n", p.Uids))

	buf.WriteString("  Children:  ")
	if p.Children == nil || len(*p.Children) == 0 {
		buf.WriteString("(none)\n")
	} else {
		buf.WriteString(fmt.Sprintf("%d process(es)\n", len(*p.Children)))
		for i, child := range *p.Children {
			if child != nil {
				buf.WriteString(fmt.Sprintf("    [%d] PID %d (%s)\n", i, child.Pid, child.Name))
			}
		}
	}

	buf.WriteString("\n")
	return buf.String()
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
		Pid:      int32(pid),
		Ppid:     int32(psPpid),
		Cmd:      psCmd,
		Name:     psName,
		Uptime:   psCreateTime,
		Uids:     psUids,
		Children: &psChildren,
		BinPath:  psBinPath,
	}
}

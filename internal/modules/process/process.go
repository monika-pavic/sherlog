package process

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	psutil "github.com/shirou/gopsutil/v4/process"
)

type PsInfo interface {
}

type ProcessInfo struct {
	pid        int32
	ppid       int32
	cmd        string
	name       string
	state      string
	uptime     int64
	uids       []uint32
	children   *[]*psutil.Process
	binPath    string
	cwd        string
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
	psCmd, _ := ps.Cmdline()
	psName, _ := ps.Name()
	psState := readStatusValue(pid, "State")
	psCreateTime, _ := ps.CreateTime()
	//psUptime := psCreateTime - time.Now().Unix()
	psUids, _ := ps.Uids()
	psChildren, _ := ps.Children()
	psBinPath, _ := ps.Exe()
	psCwd := readlinkFallback(fmt.Sprintf("/proc/%d/cwd", pid))

	return ProcessInfo{
		pid:        pid,
		ppid:       psPpid,
		cmd:        psCmd,
		name:       psName,
		state:      psState,
		uptime:     psCreateTime,
		uids:       psUids,
		children:   &psChildren,
		binPath:    psBinPath,
		cwd:        psCwd,
		eventFiles: eventFiles,
	}

}

func (p ProcessInfo) PID() int {
	return int(p.pid)
}

func (p ProcessInfo) PPID() int {
	return int(p.ppid)
}

func (p ProcessInfo) Command() string {
	return p.cmd
}

func (p ProcessInfo) Name() string {
	return p.name
}

func (p ProcessInfo) State() string {
	return p.state
}

func (p ProcessInfo) Uptime() int64 {
	return p.uptime
}

func (p ProcessInfo) UIDs() []uint32 {
	return append([]uint32(nil), p.uids...)
}

func (p ProcessInfo) BinaryPath() string {
	return p.binPath
}

func (p ProcessInfo) Cwd() string {
	return p.cwd
}

func (p ProcessInfo) EventFiles() []string {
	return append([]string(nil), p.eventFiles...)
}

func readStatusValue(pid int32, key string) string {
	file, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return ""
	}
	defer file.Close()

	prefix := key + ":"
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix))
		}
	}
	return ""
}

func readlinkFallback(path string) string {
	target, err := os.Readlink(path)
	if err != nil {
		return ""
	}
	return target
}

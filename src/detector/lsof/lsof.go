package lsof

import (
	"bufio"
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"syscall"
)

type FileID struct {
	Inode uint64
	Device uint64
}

type FileMatch struct {
	FileID string
	FilePath string
	Command string
	PID uint64
	UID uint64
}

type FileMatches = []FileMatch

# Generate a unique identifier for a file based on its inode and device numbers
func (fid *FileID) generateFileID(filePath string) {
	file := filePath
	var stat syscall.Stat_t
	if err := syscall.Stat(file, &stat); err != nil {
    	panic(err)
    }
	*fid.Inode = stat.Ino
	*fid.Device = stat.Dev
}






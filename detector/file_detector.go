package detector

import (
	"fmt"
	"path/filepath"

	"kds/model"
)

type FileDetector struct {
	Pattern string	
}

func NewFileDetector(Pattern string) *FileDetector  {
	return &FileDetector{Pattern: pattern}
}

func (d *FileDetector) Name() string {
	return "FileDetector"
}

func (d* FileDetector) Detect() ([]model.Result, error) {
	matches, err := filepath.Glob(d.Pattern)
	if err != nil {
		return nil, fmt.Errorf("glob devices: %w", err)
	}


}
package detector

import (
	"fmt"
	"path/filepath"

	"kds/model"
)

type FileDetector struct {
	Pattern string	
}

func NewFileDetector(pattern string) *FileDetector  {
	return &FileDetector{Pattern: pattern}
}

func (f *FileDetector) Name() string {
	return "FileDetector"
}

func (f *FileDetector) Detect() ([]model.Result, error) {
	matches, err := filepath.Glob(f.Pattern)
	if err != nil {
		return nil, fmt.Errorf("glob devices: %w", err)
	}

	results := make([]model.Result, 0, len(matches))
	for _, match := range matches {
		results = append(results, model.Result{
			Detector: f.Name(),
			Target:   match,
			Details: fmt.Sprintf("matched file: %s", match),
		})
	}
	return results, nil
}
package analyze

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	ErrInvalidReportID = errors.New("invalid report ID")
	ErrReportNotFound  = errors.New("report not found")
)

type ReportStorage struct {
	directory string
}

func NewReportStorage(directory string) (*ReportStorage, error) {
	if strings.TrimSpace(directory) == "" {
		return nil, errors.New("report directory must not be empty")
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return nil, fmt.Errorf("create report directory: %w", err)
	}
	return &ReportStorage{directory: directory}, nil
}

func validateReportID(id string) error {
	if len(id) != 32 {
		return ErrInvalidReportID
	}
	if _, err := hex.DecodeString(id); err != nil {
		return ErrInvalidReportID
	}
	return nil
}

func (s *ReportStorage) Save(report Report) error {
	if err := validateReportID(report.ID); err != nil {
		return err
	}
	file, err := os.CreateTemp(s.directory, ".report-*")
	if err != nil {
		return fmt.Errorf("create temporary report: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	path := filepath.Join(s.directory, report.ID+".json")
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("save report: %w", err)
	}
	return nil
}

func (s *ReportStorage) Get(id string) (Report, error) {
	if err := validateReportID(id); err != nil {
		return Report{}, err
	}
	path := filepath.Join(s.directory, id+".json")
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Report{}, fmt.Errorf("%w: %q", ErrReportNotFound, id)
		}
		return Report{}, fmt.Errorf("read report: %w", err)
	}
	var report Report
	if err := json.Unmarshal(content, &report); err != nil {
		return Report{}, fmt.Errorf("decode report: %w", err)
	}
	if report.ID != id {
		return Report{}, errors.New("stored report ID mismatch")
	}
	return report, nil
}

func (s *ReportStorage) ListByAssignment(assignmentID string) ([]Report, error) {
	entries, err := os.ReadDir(s.directory)
	if err != nil {
		return nil, fmt.Errorf("read report directory: %w", err)
	}
	reports := make([]Report, 0)
	for _, entry := range entries {
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		report, err := s.Get(id)
		if err != nil {
			return nil, fmt.Errorf("read stored report %q: %w", entry.Name(), err)
		}
		if report.AssignmentID == assignmentID {
			reports = append(reports, report)
		}
	}
	sort.Slice(reports, func(i, j int) bool {
		if reports[i].CheckedAt.Equal(reports[j].CheckedAt) {
			return reports[i].ID < reports[j].ID
		}
		return reports[i].CheckedAt.Before(reports[j].CheckedAt)
	})
	return reports, nil
}

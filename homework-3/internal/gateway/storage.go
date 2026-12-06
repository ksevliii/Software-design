package gateway

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrInvalidSubmissionID = errors.New("invalid submission ID")
	ErrSubmissionNotFound  = errors.New("submission not found")
)

type SubmissionStorage struct {
	directory string
}

func NewSubmissionStorage(directory string) (*SubmissionStorage, error) {
	if strings.TrimSpace(directory) == "" {
		return nil, errors.New("submission directory must not be empty")
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return nil, fmt.Errorf("create submission directory: %w", err)
	}
	return &SubmissionStorage{directory: directory}, nil
}

func validateSubmissionID(id string) error {
	if len(id) != 32 {
		return ErrInvalidSubmissionID
	}
	if _, err := hex.DecodeString(id); err != nil {
		return ErrInvalidSubmissionID
	}
	return nil
}

func (s *SubmissionStorage) Save(submission Submission) error {
	if err := validateSubmissionID(submission.ID); err != nil {
		return err
	}
	file, err := os.CreateTemp(s.directory, ".submission-*")
	if err != nil {
		return fmt.Errorf("create temporary submission: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(submission); err != nil {
		return fmt.Errorf("encode submission: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close submission: %w", err)
	}
	path := filepath.Join(s.directory, submission.ID+".json")
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("save submission: %w", err)
	}
	return nil
}

func (s *SubmissionStorage) Get(id string) (Submission, error) {
	if err := validateSubmissionID(id); err != nil {
		return Submission{}, err
	}
	path := filepath.Join(s.directory, id+".json")
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Submission{}, fmt.Errorf("%w: %q", ErrSubmissionNotFound, id)
		}
		return Submission{}, fmt.Errorf("read submission: %w", err)
	}
	var submission Submission
	if err := json.Unmarshal(content, &submission); err != nil {
		return Submission{}, fmt.Errorf("decode submission: %w", err)
	}
	if submission.ID != id {
		return Submission{}, errors.New("stored submission ID mismatch")
	}
	return submission, nil
}

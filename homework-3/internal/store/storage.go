package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var ErrInvalidArtifactID = errors.New("invalid artifact ID")

type Storage struct {
	directory string
}

func NewStorage(directory string) (*Storage, error) {
	if strings.TrimSpace(directory) == "" {
		return nil, errors.New("storage directory must not be empty")
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}
	return &Storage{directory: directory}, nil
}

func (s *Storage) Open(id string) (*os.File, error) {
	if len(id) != 32 {
		return nil, ErrInvalidArtifactID
	}
	if _, err := hex.DecodeString(id); err != nil {
		return nil, ErrInvalidArtifactID
	}
	path := filepath.Join(s.directory, id+".bin")
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open artifact: %w", err)
	}
	return file, nil
}

func (s *Storage) Save(reader io.Reader) (Artifact, error) {
	if reader == nil {
		return Artifact{}, errors.New("artifact reader must not be nil")
	}
	id, err := generateArtifactID()
	if err != nil {
		return Artifact{}, err
	}
	file, err := os.CreateTemp(s.directory, ".upload-*")
	if err != nil {
		return Artifact{}, fmt.Errorf("create upload file: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	defer file.Close()
	if _, err := io.Copy(file, reader); err != nil {
		return Artifact{}, fmt.Errorf("write artifact: %w", err)
	}
	if err := file.Close(); err != nil {
		return Artifact{}, fmt.Errorf("close artifact: %w", err)
	}
	path := filepath.Join(s.directory, id+".bin")
	if err := os.Rename(tempPath, path); err != nil {
		return Artifact{}, fmt.Errorf("save artifact: %w", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return Artifact{}, fmt.Errorf("read saved artifact metadata: %w", err)
	}
	return Artifact{ID: id, Size: info.Size(), CreatedAt: info.ModTime().UTC()}, nil
}

func generateArtifactID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate artifact ID: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

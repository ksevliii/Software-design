package analyze

import (
	"archive/zip"
	"bytes"
	"path"
	"strings"
)

func CheckProject(content []byte) []Check {
	checks := make([]Check, 0, 4)
	if len(content) == 0 {
		return append(checks, Check{
			Name:    "non_empty",
			Passed:  false,
			Message: "Empty file.",
		})
	}
	checks = append(checks, Check{Name: "non_empty", Passed: true, Message: "File contains data."})
	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return append(checks, Check{
			Name:    "zip_format",
			Passed:  false,
			Message: "The file is not a readable ZIP archive.",
		})
	}
	checks = append(checks, Check{
		Name:    "zip_format",
		Passed:  true,
		Message: "The structure of the ZIP archive has been read.",
	})
	var moduleDirectories []string
	var mainFiles []string
	for _, file := range archive.File {
		if file.FileInfo().IsDir() || file.UncompressedSize64 == 0 {
			continue
		}
		name := path.Clean(file.Name)
		if strings.HasPrefix(name, "/") ||
			name == ".." ||
			strings.HasPrefix(name, "../") ||
			strings.Contains(name, "\\") {
			continue
		}
		switch path.Base(name) {
		case "go.mod":
			moduleDirectories = append(moduleDirectories, path.Dir(name))
		case "main.go":
			mainFiles = append(mainFiles, name)
		}
	}
	hasModule := len(moduleDirectories) > 0
	hasMain := false
	for _, directory := range moduleDirectories {
		for _, mainFile := range mainFiles {
			if directory == "." || strings.HasPrefix(mainFile, directory+"/") {
				hasMain = true
				break
			}
		}
		if hasMain {
			break
		}
	}
	moduleMessage := "No non-empty go.mod file found."
	if hasModule {
		moduleMessage = "A non-empty go.mod was found."
	}
	mainMessage := "No non-empty main.go file found within the Go project."
	if hasMain {
		mainMessage = "A non-empty main.go file was found within the Go project."
	}
	return append(checks,
		Check{Name: "go_module", Passed: hasModule, Message: moduleMessage},
		Check{Name: "entry_point_file", Passed: hasMain, Message: mainMessage},
	)
}

func AllChecksPassed(checks []Check) bool {
	if len(checks) == 0 {
		return false
	}
	for _, check := range checks {
		if !check.Passed {
			return false
		}
	}
	return true
}

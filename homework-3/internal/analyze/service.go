package analyze

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidAnalysisRequest = errors.New("invalid analysis request")
	ErrInvalidAssignmentID    = errors.New("assignment ID must not be empty")
)

type AnalysisRequest struct {
	SubmissionID string `json:"submission_id"`
	AssignmentID string `json:"assignment_id"`
	StudentID    string `json:"student_id"`
	ArtifactID   string `json:"artifact_id"`
}

type Service struct {
	storeClient *StoreClient
	reports     *ReportStorage
}

func NewService(storeClient *StoreClient, reports *ReportStorage) (*Service, error) {
	if storeClient == nil {
		return nil, errors.New("store client must not be nil")
	}
	if reports == nil {
		return nil, errors.New("report storage must not be nil")
	}
	return &Service{storeClient: storeClient, reports: reports}, nil
}

func (s *Service) GetReport(id string) (Report, error) {
	return s.reports.Get(id)
}

func (s *Service) GetAssignmentReports(assignmentID string) (AssignmentReports, error) {
	assignmentID = strings.TrimSpace(assignmentID)
	if assignmentID == "" {
		return AssignmentReports{}, ErrInvalidAssignmentID
	}
	reports, err := s.reports.ListByAssignment(assignmentID)
	if err != nil {
		return AssignmentReports{}, fmt.Errorf("list assignment reports: %w", err)
	}
	result := AssignmentReports{AssignmentID: assignmentID, Reports: reports, Summary: ReportSummary{TotalReports: len(reports)}}
	for _, report := range reports {
		if report.Success {
			result.Summary.Successful++
		} else {
			result.Summary.Unsuccessful++
		}
	}
	return result, nil
}

func (s *Service) Analyze(ctx context.Context, request AnalysisRequest) (Report, error) {
	request.SubmissionID = strings.TrimSpace(request.SubmissionID)
	request.AssignmentID = strings.TrimSpace(request.AssignmentID)
	request.StudentID = strings.TrimSpace(request.StudentID)
	request.ArtifactID = strings.TrimSpace(request.ArtifactID)
	if request.SubmissionID == "" ||
		request.AssignmentID == "" ||
		request.StudentID == "" ||
		request.ArtifactID == "" {
		return Report{}, fmt.Errorf(
			"%w: submission_id, assignment_id, student_id and artifact_id are required",
			ErrInvalidAnalysisRequest,
		)
	}
	if len(request.ArtifactID) != 32 {
		return Report{}, fmt.Errorf(
			"%w: artifact_id must contain 32 hexadecimal characters",
			ErrInvalidAnalysisRequest,
		)
	}
	if _, err := hex.DecodeString(request.ArtifactID); err != nil {
		return Report{}, fmt.Errorf(
			"%w: artifact_id must contain 32 hexadecimal characters",
			ErrInvalidAnalysisRequest,
		)
	}
	content, err := s.storeClient.Download(ctx, request.ArtifactID)
	if err != nil {
		return Report{}, fmt.Errorf("download artifact: %w", err)
	}
	checks := CheckProject(content)
	id, err := generateReportID()
	if err != nil {
		return Report{}, err
	}
	report := Report{
		ID:           id,
		SubmissionID: request.SubmissionID,
		AssignmentID: request.AssignmentID,
		StudentID:    request.StudentID,
		ArtifactID:   request.ArtifactID,
		CheckedAt:    time.Now().UTC(),
		Success:      AllChecksPassed(checks),
		Checks:       checks,
		Status:       "completed",
	}
	if err := s.reports.Save(report); err != nil {
		return Report{}, fmt.Errorf("save analysis report: %w", err)
	}
	return report, nil
}

func generateReportID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate report ID: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

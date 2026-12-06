package gateway

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

var (
	ErrInvalidReportID     = errors.New("invalid report ID")
	ErrInvalidSubmission   = errors.New("invalid submission")
	ErrInvalidAssignmentID = errors.New("assignment ID must not be empty")
)

type SubmissionResult struct {
	Submission Submission `json:"submission"`
	Report     *Report    `json:"report"`
}

type Service struct {
	submissions *SubmissionStorage
	storeClient *StoreClient
	analysis    *AnalysisClient
}

func NewService(submissions *SubmissionStorage, storeClient *StoreClient, analysis *AnalysisClient) (*Service, error) {
	if submissions == nil {
		return nil, errors.New("submission storage must not be nil")
	}
	if storeClient == nil {
		return nil, errors.New("store client must not be nil")
	}
	if analysis == nil {
		return nil, errors.New("analysis client must not be nil")
	}
	return &Service{submissions: submissions, storeClient: storeClient, analysis: analysis}, nil
}

func (s *Service) Submit(ctx context.Context, studentID string, assignmentID string, file io.Reader) (SubmissionResult, error) {
	studentID = strings.TrimSpace(studentID)
	assignmentID = strings.TrimSpace(assignmentID)
	if studentID == "" || assignmentID == "" || file == nil {
		return SubmissionResult{}, fmt.Errorf("%w: student_id, assignment_id and file are required", ErrInvalidSubmission)
	}
	id, err := generateSubmissionID()
	if err != nil {
		return SubmissionResult{}, err
	}
	submission := Submission{
		ID:           id,
		StudentID:    studentID,
		AssignmentID: assignmentID,
		CreatedAt:    time.Now().UTC(),
		Status:       StatusReceived,
	}
	if err := s.submissions.Save(submission); err != nil {
		return SubmissionResult{}, fmt.Errorf("register submission: %w", err)
	}
	artifact, err := s.storeClient.Upload(ctx, file)
	if err != nil {
		return s.failSubmission(submission, "artifact upload failed", err)
	}
	submission.ArtifactID = artifact.ID
	submission.Status = StatusArtifactSaved
	if err := s.submissions.Save(submission); err != nil {
		return SubmissionResult{Submission: submission}, fmt.Errorf("save artifact reference: %w", err)
	}
	report, err := s.analysis.CreateReport(ctx, AnalysisRequest{
		SubmissionID: submission.ID,
		AssignmentID: submission.AssignmentID,
		StudentID:    submission.StudentID,
		ArtifactID:   submission.ArtifactID,
	})
	if err != nil {
		return s.failSubmission(submission, "analysis did not complete successfully", err)
	}
	submission.ReportID = report.ID
	submission.Status = StatusCompleted
	result := SubmissionResult{Submission: submission, Report: &report}
	if err := s.submissions.Save(submission); err != nil {
		return result, fmt.Errorf("save completed submission: %w", err)
	}
	return result, nil
}

func (s *Service) GetSubmission(id string) (Submission, error) {
	return s.submissions.Get(id)
}

func (s *Service) GetReport(ctx context.Context, id string) (Report, error) {
	if len(id) != 32 {
		return Report{}, ErrInvalidReportID
	}
	if _, err := hex.DecodeString(id); err != nil {
		return Report{}, ErrInvalidReportID
	}
	return s.analysis.GetReport(ctx, id)
}

func (s *Service) GetAssignmentReports(ctx context.Context, assignmentID string) (AssignmentReports, error) {
	assignmentID = strings.TrimSpace(assignmentID)
	if assignmentID == "" {
		return AssignmentReports{}, ErrInvalidAssignmentID
	}
	return s.analysis.GetAssignmentReports(ctx, assignmentID)
}

func (s *Service) failSubmission(submission Submission, message string, cause error) (SubmissionResult, error) {
	submission.Status = StatusFailed
	submission.Error = message
	result := SubmissionResult{Submission: submission}
	if err := s.submissions.Save(submission); err != nil {
		return result, errors.Join(cause, fmt.Errorf("save failed submission: %w", err))
	}
	return result, cause
}

func generateSubmissionID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate submission ID: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

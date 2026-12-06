package gateway

import "time"

type AnalysisRequest struct {
	SubmissionID string `json:"submission_id"`
	AssignmentID string `json:"assignment_id"`
	StudentID    string `json:"student_id"`
	ArtifactID   string `json:"artifact_id"`
}

type Check struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type Report struct {
	ID           string    `json:"id"`
	SubmissionID string    `json:"submission_id"`
	AssignmentID string    `json:"assignment_id"`
	StudentID    string    `json:"student_id"`
	ArtifactID   string    `json:"artifact_id"`
	CheckedAt    time.Time `json:"checked_at"`
	Status       string    `json:"status"`
	Success      bool      `json:"success"`
	Checks       []Check   `json:"checks"`
}

type ReportSummary struct {
	TotalReports int `json:"total_reports"`
	Successful   int `json:"successful"`
	Unsuccessful int `json:"unsuccessful"`
}

type AssignmentReports struct {
	AssignmentID string        `json:"assignment_id"`
	Summary      ReportSummary `json:"summary"`
	Reports      []Report      `json:"reports"`
}

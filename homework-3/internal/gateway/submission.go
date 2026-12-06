package gateway

import "time"

type SubmissionStatus string

const (
	StatusReceived      SubmissionStatus = "received"
	StatusArtifactSaved SubmissionStatus = "artifact_saved"
	StatusCompleted     SubmissionStatus = "completed"
	StatusFailed        SubmissionStatus = "failed"
)

type Submission struct {
	ID           string           `json:"id"`
	StudentID    string           `json:"student_id"`
	AssignmentID string           `json:"assignment_id"`
	CreatedAt    time.Time        `json:"created_at"`
	ArtifactID   string           `json:"artifact_id"`
	ReportID     string           `json:"report_id"`
	Status       SubmissionStatus `json:"status"`
	Error        string           `json:"error"`
}

package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxAnalysisResponseSize = 1 << 20

type AnalysisClient struct {
	baseURL string
	client  *http.Client
}

func NewAnalysisClient(baseURL string) (*AnalysisClient, error) {
	address, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse analysis URL: %w", err)
	}
	if (address.Scheme != "http" && address.Scheme != "https") ||
		address.Host == "" ||
		address.User != nil ||
		address.RawQuery != "" ||
		address.Fragment != "" {
		return nil, errors.New("invalid analysis URL")
	}
	return &AnalysisClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 15 * time.Second},
	}, nil
}

func (c *AnalysisClient) CreateReport(ctx context.Context, input AnalysisRequest) (Report, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return Report{}, fmt.Errorf("encode analysis request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/reports", bytes.NewReader(body))
	if err != nil {
		return Report{}, fmt.Errorf("create analysis request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.client.Do(request)
	if err != nil {
		return Report{}, &UpstreamError{Service: "analyze", Cause: err}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return Report{}, &UpstreamError{Service: "analyze", StatusCode: response.StatusCode}
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maxAnalysisResponseSize+1))
	if err != nil {
		return Report{}, &UpstreamError{Service: "analyze", Cause: fmt.Errorf("read analysis response: %w", err)}
	}
	if len(content) > maxAnalysisResponseSize {
		return Report{}, &UpstreamError{Service: "analyze", Cause: errors.New("analysis response is too large")}
	}
	var report Report
	if err := json.Unmarshal(content, &report); err != nil {
		return Report{}, &UpstreamError{Service: "analyze", Cause: fmt.Errorf("decode analysis response: %w", err)}
	}
	if report.ID == "" ||
		report.SubmissionID != input.SubmissionID ||
		report.AssignmentID != input.AssignmentID ||
		report.StudentID != input.StudentID ||
		report.ArtifactID != input.ArtifactID ||
		report.Status != "completed" ||
		len(report.Checks) == 0 {
		return Report{}, &UpstreamError{Service: "analyze", Cause: errors.New("invalid analysis report")}
	}
	return report, nil
}

func (c *AnalysisClient) GetReport(ctx context.Context, id string) (Report, error) {
	var report Report
	if err := c.getJSON(ctx, "/reports/"+url.PathEscape(id), &report); err != nil {
		return Report{}, err
	}
	if report.ID != id {
		return Report{}, &UpstreamError{Service: "analyze", Cause: errors.New("report ID mismatch")}
	}
	return report, nil
}

func (c *AnalysisClient) GetAssignmentReports(ctx context.Context, assignmentID string) (AssignmentReports, error) {
	var result AssignmentReports
	if err := c.getJSON(ctx,
		"/assignments/"+url.PathEscape(assignmentID)+"/reports", &result); err != nil {
		return AssignmentReports{}, err
	}
	if result.AssignmentID != assignmentID {
		return AssignmentReports{}, &UpstreamError{Service: "analyze", Cause: errors.New("assignment ID mismatch")}
	}
	return result, nil
}

func (c *AnalysisClient) getJSON(ctx context.Context, path string, result any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("create analysis query: %w", err)
	}
	response, err := c.client.Do(request)
	if err != nil {
		return &UpstreamError{Service: "analyze", Cause: err}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return &UpstreamError{Service: "analyze", StatusCode: response.StatusCode}
	}
	content, err := io.ReadAll(
		io.LimitReader(response.Body, maxAnalysisResponseSize+1),
	)
	if err != nil {
		return &UpstreamError{Service: "analyze", Cause: fmt.Errorf("read analysis response: %w", err)}
	}
	if len(content) > maxAnalysisResponseSize {
		return &UpstreamError{Service: "analyze", Cause: errors.New("analysis response is too large")}
	}
	if err := json.Unmarshal(content, result); err != nil {
		return &UpstreamError{Service: "analyze", Cause: fmt.Errorf("decode analysis response: %w", err)}
	}
	return nil
}

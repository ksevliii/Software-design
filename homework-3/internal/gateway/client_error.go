package gateway

import "fmt"

type UpstreamError struct {
	Service    string
	StatusCode int
	Cause      error
}

func (e *UpstreamError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Service, e.Cause)
	}
	return fmt.Sprintf("%s returned HTTP %d", e.Service, e.StatusCode)
}

func (e *UpstreamError) Unwrap() error {
	return e.Cause
}

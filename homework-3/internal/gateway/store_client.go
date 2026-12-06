package gateway

import (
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

const maxStoreResponseSize = 64 << 10

type Artifact struct {
	ID        string    `json:"id"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

type StoreClient struct {
	baseURL string
	client  *http.Client
}

func NewStoreClient(baseURL string) (*StoreClient, error) {
	address, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse store URL: %w", err)
	}
	if (address.Scheme != "http" && address.Scheme != "https") ||
		address.Host == "" ||
		address.User != nil ||
		address.RawQuery != "" ||
		address.Fragment != "" {
		return nil, errors.New("invalid store URL")
	}
	return &StoreClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (c *StoreClient) Upload(ctx context.Context, content io.Reader) (Artifact, error) {
	if content == nil {
		return Artifact{}, errors.New("artifact reader must not be nil")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/artifacts", content)
	if err != nil {
		return Artifact{}, fmt.Errorf("create upload request: %w", err)
	}
	request.Header.Set("Content-Type", "application/octet-stream")
	response, err := c.client.Do(request)
	if err != nil {
		return Artifact{}, &UpstreamError{Service: "store", Cause: err}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return Artifact{}, &UpstreamError{Service: "store", StatusCode: response.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxStoreResponseSize+1))
	if err != nil {
		return Artifact{}, &UpstreamError{Service: "store", Cause: fmt.Errorf("read upload response: %w", err)}
	}
	if len(body) > maxStoreResponseSize {
		return Artifact{}, &UpstreamError{Service: "store", Cause: errors.New("upload response is too large")}
	}
	var artifact Artifact
	if err := json.Unmarshal(body, &artifact); err != nil {
		return Artifact{}, &UpstreamError{Service: "store", Cause: fmt.Errorf("decode upload response: %w", err)}
	}
	if artifact.ID == "" || artifact.Size < 0 {
		return Artifact{}, &UpstreamError{Service: "store", Cause: errors.New("invalid artifact metadata")}
	}
	return artifact, nil
}

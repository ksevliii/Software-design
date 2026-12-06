package analyze

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxDownloadSize = 10 << 20

var (
	ErrArtifactNotFound = errors.New("artifact not found")
	ErrStoreUnavailable = errors.New("store unavailable")
	ErrArtifactTooLarge = errors.New("artifact exceeds download limit")
)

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

func (c *StoreClient) Download(ctx context.Context, artifactID string) ([]byte, error) {
	address := c.baseURL + "/artifacts/" + url.PathEscape(artifactID)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("create download request: %w", err)
	}
	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrStoreUnavailable, err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, fmt.Errorf("%w: %q", ErrArtifactNotFound, artifactID)
	default:
		return nil, fmt.Errorf(
			"store returned unexpected HTTP status %d",
			response.StatusCode,
		)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maxDownloadSize+1))
	if err != nil {
		return nil, fmt.Errorf("%w: read artifact: %w", ErrStoreUnavailable, err)
	}
	if len(content) > maxDownloadSize {
		return nil, ErrArtifactTooLarge
	}
	return content, nil
}

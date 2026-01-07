package provider

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"git.sr.ht/~birkedal/unz/internal/progress"
)

// httpClient is a shared HTTP client with sensible timeouts.
// Note: We don't set a total Timeout since downloads can be large and slow.
// The context passed to Create() handles cancellation.
var httpClient = &http.Client{
	Transport: &http.Transport{
		ResponseHeaderTimeout: 30 * time.Second,
	},
}

type httpProvider struct {
	url      string
	response *http.Response
}

// HTTPProviderFactory creates HTTP-based providers
type HTTPProviderFactory struct{}

func (h *HTTPProviderFactory) CanHandle(input string) bool {
	u, err := url.Parse(input)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func (h *HTTPProviderFactory) Create(ctx context.Context, input string) (SourceProvider, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, input, nil)
	if err != nil {
		return nil, fmt.Errorf("could not create request for %s: %w", input, err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not fetch URL %s: %w", input, err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("http request failed with status: %s", resp.Status)
	}

	return &httpProvider{
		url:      input,
		response: resp,
	}, nil
}

func (p *httpProvider) Open() (io.Reader, error) {
	return p.response.Body, nil
}

func (p *httpProvider) Close() error {
	if p.response != nil && p.response.Body != nil {
		return p.response.Body.Close()
	}
	return nil
}

func (p *httpProvider) CanSeek() bool {
	return false
}

func (p *httpProvider) GetSeeker() io.ReadSeeker {
	return nil
}

func (p *httpProvider) GetSize() int64 {
	if p.response != nil && p.response.ContentLength > 0 {
		return p.response.ContentLength
	}
	return 0
}

func (p *httpProvider) GetPath() string {
	return p.url
}

func (p *httpProvider) SetupProgress(reporter progress.Reporter) {
	if reporter != nil {
		reporter.SetDownloadingAndExtracting()
		reporter.SetFile(p.url)
		if size := p.GetSize(); size > 0 {
			reporter.SetTotal(size)
		}
	}
}

func (p *httpProvider) CanTrackProgress() bool {
	return true // HTTP streams can always track progress
}

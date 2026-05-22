package external

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"

	"gateway-service/internal/domain"
)

type HTTPUpstreamClient struct {
	client *http.Client
}

func NewHTTPUpstreamClient(timeout time.Duration) *HTTPUpstreamClient {
	return &HTTPUpstreamClient{
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (h *HTTPUpstreamClient) Forward(ctx context.Context, req domain.UpstreamRequest) (domain.UpstreamResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, bytes.NewReader(req.Body))
	if err != nil {
		return domain.UpstreamResponse{}, err
	}

	for key, value := range req.Headers {
		if value == "" {
			continue
		}
		httpReq.Header.Set(key, value)
	}

	resp, err := h.client.Do(httpReq)
	if err != nil {
		return domain.UpstreamResponse{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return domain.UpstreamResponse{}, err
	}

	headers := make(map[string]string, len(resp.Header))
	for key, values := range resp.Header {
		if len(values) == 0 {
			continue
		}
		headers[key] = values[0]
	}

	return domain.UpstreamResponse{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       body,
	}, nil
}

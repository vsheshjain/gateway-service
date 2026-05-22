package external

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"

	domaingw "gateway-service/internal/domain/gateway"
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

func (h *HTTPUpstreamClient) Forward(ctx context.Context, req domaingw.UpstreamRequest) (domaingw.UpstreamResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, bytes.NewReader(req.Body))
	if err != nil {
		return domaingw.UpstreamResponse{}, err
	}

	for key, value := range req.Headers {
		if value == "" {
			continue
		}
		httpReq.Header.Set(key, value)
	}

	resp, err := h.client.Do(httpReq)
	if err != nil {
		return domaingw.UpstreamResponse{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return domaingw.UpstreamResponse{}, err
	}

	headers := make(map[string]string, len(resp.Header))
	for key, values := range resp.Header {
		if len(values) == 0 {
			continue
		}
		headers[key] = values[0]
	}

	return domaingw.UpstreamResponse{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       body,
	}, nil
}

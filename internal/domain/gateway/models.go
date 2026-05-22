package gateway

// Request is the controller -> usecase input contract.
type Request struct {
	Method  string
	Path    string
	Headers map[string]string
	Query   map[string]string
	Body    []byte
}

// Response is the usecase -> controller output contract.
type Response struct {
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

// UpstreamRequest defines a normalized outbound request shape.
type UpstreamRequest struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    []byte
}

// UpstreamResponse defines the outbound response returned by an external adapter.
type UpstreamResponse struct {
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

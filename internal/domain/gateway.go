package domain

// GatewayRequest is the controller -> usecase input contract.
type GatewayRequest struct {
	Method  string
	Path    string
	Headers map[string]string
	Query   map[string]string
	Body    []byte
}

// GatewayResponse is the usecase -> controller output contract.
type GatewayResponse struct {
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

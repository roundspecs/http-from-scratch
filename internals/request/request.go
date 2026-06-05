package request

import (
	"errors"
	"io"
	"strings"
)

type RequestLine struct {
	Method        string
	HttpVersion   string
	RequestTarget string
}

type Request struct {
	RequestLine RequestLine
}

var ErrMalformedReqLine error = errors.New("malformed request line")

func parseRequestLine(s string) (*RequestLine, int, error) {
	r := &RequestLine{}

	idx := strings.Index(s, "\n")
	if idx == -1 {
		return nil, 0, nil
	}

	startLine := strings.TrimSpace(s[:idx]) // Removes the \r (if any)

	parts := strings.Split(startLine, " ")
	if len(parts) != 3 {
		return nil, 0, ErrMalformedReqLine
	}

	// Method
	r.Method = parts[0]
	if r.Method != "GET" {
		return nil, 0, ErrMalformedReqLine
	}

	// Targe
	r.RequestTarget = parts[1]

	// HttpVersion
	httpParts := strings.Split(parts[2], "/")
	if len(httpParts) != 2 || httpParts[0] != "HTTP" || httpParts[1] != "1.1" {
		return nil, 0, ErrMalformedReqLine
	}
	r.HttpVersion = httpParts[1]

	return r, idx + 1, nil
}

func FromReader(reader io.Reader) (*Request, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	rl, _, err := parseRequestLine(string(data))
	if err != nil {
		return nil, err
	}

	return &Request{RequestLine: *rl}, err
}

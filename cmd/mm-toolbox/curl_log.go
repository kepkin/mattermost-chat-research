package main

import (
	"log"
	"net/http"

	"github.com/moul/http2curl"
)

// CurlLogRoundTripper implements http.RoundTripper
type CurlLogRoundTripper struct {
	Base http.RoundTripper
}

func (l *CurlLogRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// 1. Generate the curl command
	command, err := http2curl.GetCurlCommand(req)
	if err == nil {
		log.Printf("\n--- DEBUG: OUTGOING REQUEST ---\n%s\n-------------------------------\n", command)
	}

	base := l.Base
	if base == nil {
		base = http.DefaultTransport
	}
	// 2. Execute the actual request using the underlying transport
	return base.RoundTrip(req)
}

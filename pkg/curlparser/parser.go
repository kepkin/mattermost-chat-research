package curlparser

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
)

// HeaderRoundTripper is a RoundTripper that adds headers to all requests.
type HeaderRoundTripper struct {
	Headers http.Header
	Base    http.RoundTripper
}

func (h *HeaderRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	for name, values := range h.Headers {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	base := h.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}

func parseHeaderValue(header string) (string, string, error) {
	parts := strings.SplitN(header, ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid header format: %s", header)
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
}

// ParseCurl parses a curl invocation string and returns an http.Client.
// It extracts User-Agent and Cookies specifically, as requested.
func ParseCurl(curlCmd string) (http.CookieJar, string, http.Header, error) {
	args, err := splitArgs(curlCmd)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to split curl command: %w", err)
	}

	var targetURL string
	headers := make(http.Header)
	var cookieStr string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-H" || arg == "--header":
			if i+1 < len(args) {
				i++
				headerVal := args[i]
				key, val, err := parseHeaderValue(headerVal)
				if err != nil {
					return nil, "", nil, err
				}
				headers.Add(key, val)
			}
		case arg == "-b" || arg == "--cookie":
			if i+1 < len(args) {
				i++
				cookieStr = args[i]
			}
		case strings.HasPrefix(arg, "-H"):
			headerVal := strings.TrimPrefix(arg, "-H")
			key, val, err := parseHeaderValue(headerVal)
			if err != nil {
				return nil, "", nil, err
			}
			headers.Add(key, val)
		case strings.HasPrefix(arg, "-b"):
			cookieStr = strings.TrimPrefix(arg, "-b")
		case !strings.HasPrefix(arg, "-") && targetURL == "" && arg != "curl":
			// Simple heuristic for URL: first non-flag argument that isn't 'curl'
			targetURL = arg
		}
	}

	if targetURL == "" {
		return nil, "", nil, fmt.Errorf("could not find target URL in curl command")
	}

	u, err := url.Parse(targetURL)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to parse target URL %q: %w", targetURL, err)
	}
	// Cookies must be set without path
	u.Path = ""
	u.RawPath = ""

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to create cookie jar: %w", err)
	}

	// Extract cookies from -b or -H 'Cookie: ...'
	if cookieStr != "" {
		cookies, err := parseCookieHeader(cookieStr)
		if err == nil {
			jar.SetCookies(u, cookies)
		}
	} else if c := headers.Get("Cookie"); c != "" {
		cookies, err := parseCookieHeader(c)
		if err == nil {
			jar.SetCookies(u, cookies)
		}
		headers.Del("Cookie") // Remove it from headers as it's in the jar
	} else {
		return nil, "", nil, fmt.Errorf("could not find cookies in curl command")
	}

	return jar, u.String(), headers, nil
}

func NewClientFromCurl(curlCmd string) (*http.Client, string, error) {
	jar, endpoint, headers, err := ParseCurl(curlCmd)
	if err != nil {
		return nil, "", err
	}
	requiredHeaders := []string{
		"User-Agent",
		"X-CSRF-Token",
	}

	// Prepare client headers
	clientHeaders := make(http.Header)
	for _, v := range requiredHeaders {
		if cookieVal := headers.Get(v); v != "" {
			clientHeaders.Set(v, cookieVal)
			headers.Del(v)
		}
	}
	clientHeaders.Set("cache-control", "no-cache")
	clientHeaders.Set("content-type", "application/json")
	clientHeaders.Set("x-requested-with", "XMLHttpRequest")

	client := &http.Client{
		Jar: jar,
	}

	if len(clientHeaders) > 0 {
		client.Transport = &HeaderRoundTripper{
			Headers: clientHeaders,
		}
	}

	return client, endpoint, nil
}

func parseCookieHeader(s string) ([]*http.Cookie, error) {
	// http.ParseCookie expects the value of the Cookie header
	fakeReq := &http.Request{Header: http.Header{"Cookie": {s}}}
	return fakeReq.Cookies(), nil
}

// splitArgs is a simple shell-word splitter that handles quotes and basic escapes.
func splitArgs(s string) ([]string, error) {
	var args []string
	var current strings.Builder
	inQuotes := false
	quoteChar := rune(0)
	escaped := false

	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if escaped {
			current.WriteRune(r)
			escaped = false
			continue
		}

		if r == '\\' {
			// Handle line continuation if it's followed by newline
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++ // skip newline
				continue
			}
			escaped = true
			continue
		}

		if inQuotes {
			if r == quoteChar {
				inQuotes = false
				quoteChar = rune(0)
			} else {
				current.WriteRune(r)
			}
			continue
		}

		if r == '"' || r == '\'' {
			inQuotes = true
			quoteChar = r
			continue
		}

		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
			continue
		}

		current.WriteRune(r)
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	if inQuotes {
		return nil, fmt.Errorf("unclosed quotes in command")
	}

	return args, nil
}

package controllers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// generatedRequestIDPattern matches the format of generated IDs:
// 32-character lowercase hex strings.
var generatedRequestIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// captureContextHandler returns a handler that records the request ID found
// in the request context, so tests can assert context propagation.
func captureContextHandler(seen *string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})
}

func TestRequestIDMiddlewareSuppliedID(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "simple alphanumeric", input: "abc123"},
		{name: "with dashes", input: "abc-123"},
		{name: "with underscore and dot", input: "req_1.2"},
		{name: "exactly max length", input: strings.Repeat("a", maxRequestIDLength)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen string
			handler := RequestIDMiddleware(captureContextHandler(&seen))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(RequestIDHeader, tt.input)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if got := rr.Header().Get(RequestIDHeader); got != tt.input {
				t.Errorf("response %s header: got %q want %q", RequestIDHeader, got, tt.input)
			}
			if seen != tt.input {
				t.Errorf("context request ID: got %q want %q", seen, tt.input)
			}
		})
	}
}

func TestRequestIDMiddlewareInvalidIDs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty header value", input: ""},
		{name: "exceeds max length", input: strings.Repeat("a", maxRequestIDLength+1)},
		{name: "contains space", input: "abc 123"},
		{name: "contains newline", input: "abc\n123"},
		{name: "contains angle brackets", input: "<script>"},
		{name: "contains colon", input: "abc:123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen string
			handler := RequestIDMiddleware(captureContextHandler(&seen))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.input != "" {
				req.Header.Set(RequestIDHeader, tt.input)
			}
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			got := rr.Header().Get(RequestIDHeader)
			if got == tt.input {
				t.Errorf("invalid ID %q was reused; expected a generated ID", tt.input)
			}
			if !generatedRequestIDPattern.MatchString(got) {
				t.Errorf("generated ID %q does not match 32-char lowercase hex format", got)
			}
			if seen != got {
				t.Errorf("context request ID %q does not match response header %q", seen, got)
			}
		})
	}
}

func TestRequestIDMiddlewareMissingHeader(t *testing.T) {
	var seen string
	handler := RequestIDMiddleware(captureContextHandler(&seen))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	got := rr.Header().Get(RequestIDHeader)
	if got == "" {
		t.Fatal("response X-Request-ID header is empty; expected a generated ID")
	}
	if !generatedRequestIDPattern.MatchString(got) {
		t.Errorf("generated ID %q does not match 32-char lowercase hex format", got)
	}
	if seen != got {
		t.Errorf("context request ID %q does not match response header %q", seen, got)
	}
}

func TestRequestIDMiddlewareGeneratedIDsAreUnique(t *testing.T) {
	const n = 1000
	seen := make(map[string]struct{}, n)
	for i := 0; i < n; i++ {
		id := generateRequestID()
		if !generatedRequestIDPattern.MatchString(id) {
			t.Fatalf("generated ID %q does not match 32-char lowercase hex format", id)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("generated duplicate request ID %q after %d IDs", id, i)
		}
		seen[id] = struct{}{}
	}
}

func TestRequestIDFromContextAbsent(t *testing.T) {
	if got := RequestIDFromContext(context.Background()); got != "" {
		t.Errorf("RequestIDFromContext on empty context: got %q want %q", got, "")
	}
}

func TestHealthRouteRequestID(t *testing.T) {
	t.Run("missing header gets generated ID", func(t *testing.T) {
		mux := http.NewServeMux()
		InitialzeControllers(mux)

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Fatalf("mux returned wrong status code: got %v want %v", status, http.StatusOK)
		}
		got := rr.Header().Get(RequestIDHeader)
		if !generatedRequestIDPattern.MatchString(got) {
			t.Errorf("generated ID %q does not match 32-char lowercase hex format", got)
		}
	})

	t.Run("supplied valid header is echoed", func(t *testing.T) {
		mux := http.NewServeMux()
		InitialzeControllers(mux)

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Header.Set(RequestIDHeader, "trace-42")
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Fatalf("mux returned wrong status code: got %v want %v", status, http.StatusOK)
		}
		if got := rr.Header().Get(RequestIDHeader); got != "trace-42" {
			t.Errorf("response %s header: got %q want %q", RequestIDHeader, got, "trace-42")
		}
	})

	t.Run("supplied invalid header is replaced", func(t *testing.T) {
		mux := http.NewServeMux()
		InitialzeControllers(mux)

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Header.Set(RequestIDHeader, "bad id\ninjected")
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Fatalf("mux returned wrong status code: got %v want %v", status, http.StatusOK)
		}
		got := rr.Header().Get(RequestIDHeader)
		if !generatedRequestIDPattern.MatchString(got) {
			t.Errorf("invalid supplied ID was not replaced: got %q", got)
		}
	})
}
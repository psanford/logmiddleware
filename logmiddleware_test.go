package logmiddleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestID(t *testing.T) {
	tests := []struct {
		name   string
		header string
	}{
		{"lambdahttp", "X-LambdaHttp-Aws-Request-Id"},
		{"lambda web", "lambda-web-request-id"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			orig := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
			defer slog.SetDefault(orig)

			h := New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				LgrFromContext(r.Context()).Info("inner")
			}))

			req := httptest.NewRequest("GET", "/foo", nil)
			req.Header.Set(tc.header, "abc123")
			h.ServeHTTP(httptest.NewRecorder(), req)

			lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
			if len(lines) != 2 {
				t.Fatalf("expected 2 log lines, got %d: %s", len(lines), buf.String())
			}
			for _, line := range lines {
				var rec map[string]any
				err := json.Unmarshal([]byte(line), &rec)
				if err != nil {
					t.Fatal(err)
				}
				if rec["aws_request_id"] != "abc123" {
					t.Errorf("%s: aws_request_id=%v", rec["msg"], rec["aws_request_id"])
				}
			}
		})
	}
}

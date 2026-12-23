package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sakuplan/api/internal/ports"
)

const testKey = "test-key-not-real"

var testFacts = ports.SuggestionFacts{ReasonCode: "SPENDING_ABOVE_ALLOCATION", CategoryName: "Makanan", AverageAmount: 1_230_000, CurrentAmount: 1_000_000, SuggestedAmount: 1_240_000}

func newTestExplainer(t *testing.T, handler http.HandlerFunc) (*Explainer, *bytes.Buffer) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	logs := &bytes.Buffer{}
	return NewExplainer(Config{BaseURL: server.URL + "/v1/", APIKey: testKey, Model: "test-model"}, slog.New(slog.NewTextHandler(logs, nil))), logs
}

func TestExplainSendsOnlyTheFacts(t *testing.T) {
	var got map[string]any
	explainer, logs := newTestExplainer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer "+testKey {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"Naikkan alokasi."}}]}`)
	})
	text, err := explainer.Explain(context.Background(), testFacts)
	if err != nil || text != "Naikkan alokasi." {
		t.Fatalf("got %q, %v", text, err)
	}
	if len(got) != 3 || got["model"] != "test-model" || got["max_tokens"] == nil {
		t.Fatalf("unexpected request fields: %v", got)
	}
	messages, _ := got["messages"].([]any)
	if len(messages) != 2 {
		t.Fatalf("expected system and user messages, got %v", messages)
	}
	user, _ := messages[1].(map[string]any)
	const want = `{"reason_code":"SPENDING_ABOVE_ALLOCATION","kategori":"Makanan","rata_rata_pengeluaran_per_bulan_rupiah":1230000,"alokasi_sekarang_rupiah":1000000,"alokasi_disarankan_rupiah":1240000}`
	if user["content"] != want {
		t.Fatalf("user message = %v", user["content"])
	}
	if out := logs.String(); strings.Contains(out, testKey) || strings.Contains(out, "1230000") || !strings.Contains(out, "outcome=ok") {
		t.Fatalf("unexpected log: %s", out)
	}
}

func TestExplainFailures(t *testing.T) {
	respond := func(status int, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		}
	}
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"provider error", respond(http.StatusTooManyRequests, `{"error":"quota for `+testKey+`"}`), "status_429"},
		{"malformed", respond(http.StatusOK, "<html>"), "decode_response"},
		{"no choices", respond(http.StatusOK, `{"choices":[]}`), "empty_response"},
		{"blank text", respond(http.StatusOK, `{"choices":[{"message":{"content":"  "}}]}`), "empty_response"},
		{"oversized", respond(http.StatusOK, `{"choices":[{"message":{"content":"`+strings.Repeat("a", maxResponseBytes)+`"}}]}`), "decode_response"},
		{"redirect is not followed", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/elsewhere" {
				t.Error("redirect followed")
			}
			http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
		}, "status_307"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			explainer, logs := newTestExplainer(t, tc.handler)
			_, err := explainer.Explain(context.Background(), testFacts)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
			if strings.Contains(logs.String(), testKey) {
				t.Fatal("key in log")
			}
		})
	}
}

func TestExplainHonoursDeadline(t *testing.T) {
	release := make(chan struct{})
	explainer, _ := newTestExplainer(t, func(http.ResponseWriter, *http.Request) { <-release })
	defer close(release)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := explainer.Explain(ctx, testFacts); err == nil || err.Error() != "timeout" {
		t.Fatalf("got %v, want timeout", err)
	}
}
